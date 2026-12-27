package hitechcloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// DefaultMaxBodyBytes limits webhook bodies read by the middleware (2 MiB).
const DefaultMaxBodyBytes int64 = 2 << 20

// Sentinel errors. Product verifiers wrap their SDK error with ErrInvalidSignature (or return ErrNotConfigured
// when the secret is missing); any other error is also treated as an invalid delivery.
var (
	ErrInvalidSignature = errors.New("hitechcloud: invalid webhook signature")
	ErrNotConfigured    = errors.New("hitechcloud: webhook secret is not configured")
	ErrBody             = errors.New("hitechcloud: could not read the request body")
)

// Verifier verifies one webhook delivery (raw body and headers) and returns its event.
type Verifier[E any] interface {
	Verify(payload []byte, header http.Header) (E, error)
}

// VerifierFunc adapts a function to Verifier.
type VerifierFunc[E any] func(payload []byte, header http.Header) (E, error)

// Verify calls f.
func (f VerifierFunc[E]) Verify(payload []byte, header http.Header) (E, error) {
	return f(payload, header)
}

// Rejection is the HTTP answer for a failed verification.
type Rejection struct {
	Status  int    `json:"-"`
	OK      bool   `json:"ok"`
	Code    string `json:"error"`
	Message string `json:"message"`
}

// Reject classifies an error: 500 webhook_secret_not_configured, 413/400 invalid_body, otherwise 401
// invalid_signature.
func Reject(err error) Rejection {
	var tooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, ErrNotConfigured):
		return Rejection{Status: http.StatusInternalServerError, Code: "webhook_secret_not_configured", Message: ErrNotConfigured.Error()}
	case errors.As(err, &tooLarge):
		return Rejection{Status: http.StatusRequestEntityTooLarge, Code: "invalid_body", Message: "request body too large"}
	case errors.Is(err, ErrBody):
		return Rejection{Status: http.StatusBadRequest, Code: "invalid_body", Message: err.Error()}
	default:
		return Rejection{Status: http.StatusUnauthorized, Code: "invalid_signature", Message: err.Error()}
	}
}

// WriteRejection writes the JSON answer for err.
func WriteRejection(w http.ResponseWriter, err error) {
	writeJSON(w, Reject(err))
}

func writeJSON(w http.ResponseWriter, r Rejection) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(r.Status)
	_ = json.NewEncoder(w).Encode(r)
}

// Option customises the webhook middleware and adapters.
type Option func(*options)

type options struct {
	maxBodyBytes int64
	onError      func(http.ResponseWriter, *http.Request, error)
}

// WithMaxBodyBytes changes the body limit (default DefaultMaxBodyBytes).
func WithMaxBodyBytes(n int64) Option { return func(o *options) { o.maxBodyBytes = n } }

// WithErrorHandler replaces the JSON rejection of the net/http middleware.
func WithErrorHandler(f func(http.ResponseWriter, *http.Request, error)) Option {
	return func(o *options) { o.onError = f }
}

func buildOptions(opts []Option) options {
	o := options{maxBodyBytes: DefaultMaxBodyBytes}
	for _, f := range opts {
		f(&o)
	}
	return o
}

// MaxBodyBytes returns the body limit selected by opts (for adapters).
func MaxBodyBytes(opts ...Option) int64 { return buildOptions(opts).maxBodyBytes }

// ReadAndVerify reads the body of r (up to the limit), restores it so later handlers can read it again and
// verifies it. w may be nil.
func ReadAndVerify[E any](v Verifier[E], w http.ResponseWriter, r *http.Request, opts ...Option) (E, error) {
	var zero E
	o := buildOptions(opts)
	body := r.Body
	if body == nil {
		body = http.NoBody
	}
	if o.maxBodyBytes > 0 {
		body = http.MaxBytesReader(w, body, o.maxBodyBytes)
	}
	raw, err := io.ReadAll(body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return zero, err
		}
		return zero, fmt.Errorf("%w: %w", ErrBody, err)
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	return v.Verify(raw, r.Header)
}

type eventKey[E any] struct{}

// WithEvent stores a verified event in ctx.
func WithEvent[E any](ctx context.Context, event E) context.Context {
	return context.WithValue(ctx, eventKey[E]{}, event)
}

// EventFrom returns the verified event stored by the middleware.
func EventFrom[E any](ctx context.Context) (E, bool) {
	e, ok := ctx.Value(eventKey[E]{}).(E)
	return e, ok
}

// Webhook returns net/http middleware that verifies every request with v. On success the event is available
// to the next handler through EventFrom[E](r.Context()); on failure it answers JSON
// {"ok":false,"error":"invalid_signature","message":...} with status 401 (500 when no secret is configured).
func Webhook[E any](v Verifier[E], opts ...Option) func(http.Handler) http.Handler {
	o := buildOptions(opts)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			event, err := ReadAndVerify(v, w, r, opts...)
			if err != nil {
				if o.onError != nil {
					o.onError(w, r, err)
				} else {
					WriteRejection(w, err)
				}
				return
			}
			next.ServeHTTP(w, r.WithContext(WithEvent(r.Context(), event)))
		})
	}
}

// WebhookHandler is Webhook wrapped around a typed handler function.
func WebhookHandler[E any](v Verifier[E], handle func(http.ResponseWriter, *http.Request, E), opts ...Option) http.Handler {
	return Webhook(v, opts...)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		event, _ := EventFrom[E](r.Context())
		handle(w, r, event)
	}))
}
