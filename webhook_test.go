package hitechcloud

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testBody = `{"event":"test.event","data":{"id":1}}`

type testEvent struct {
	Event string `json:"event"`
}

func testVerifier(secret string) Verifier[testEvent] {
	return VerifierFunc[testEvent](func(payload []byte, h http.Header) (testEvent, error) {
		var e testEvent
		if secret == "" {
			return e, ErrNotConfigured
		}
		if h.Get("X-Test-Signature") != fmt.Sprintf("sig-%d", len(payload)) {
			return e, fmt.Errorf("%w: signature mismatch", ErrInvalidSignature)
		}
		err := json.Unmarshal(payload, &e)
		return e, err
	})
}

func handler(secret string, opts ...Option) http.Handler {
	return WebhookHandler(testVerifier(secret), func(w http.ResponseWriter, r *http.Request, e testEvent) {
		again, _ := io.ReadAll(r.Body) // the body stays readable
		_, _ = fmt.Fprintf(w, "%s:%d", e.Event, len(again))
	}, opts...)
}

func do(h http.Handler, sig string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(testBody))
	if sig != "" {
		req.Header.Set("X-Test-Signature", sig)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func code(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type %q", ct)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != false {
		t.Fatalf("ok = %v", body["ok"])
	}
	return body["error"].(string)
}

var validSig = fmt.Sprintf("sig-%d", len(testBody))

func TestWebhookAccepts(t *testing.T) {
	rec := do(handler("whsec_test"), validSig)
	if rec.Code != http.StatusOK || rec.Body.String() != fmt.Sprintf("test.event:%d", len(testBody)) {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestWebhookRejects(t *testing.T) {
	for _, sig := range []string{"sig-0", ""} {
		rec := do(handler("whsec_test"), sig)
		if rec.Code != http.StatusUnauthorized || code(t, rec) != "invalid_signature" {
			t.Fatalf("sig %q: %d %s", sig, rec.Code, rec.Body.String())
		}
	}
}

func TestWebhookNotConfigured(t *testing.T) {
	rec := do(handler(""), validSig)
	if rec.Code != http.StatusInternalServerError || code(t, rec) != "webhook_secret_not_configured" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestWebhookBodyLimit(t *testing.T) {
	rec := do(handler("whsec_test", WithMaxBodyBytes(8)), validSig)
	if rec.Code != http.StatusRequestEntityTooLarge || code(t, rec) != "invalid_body" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestWebhookCustomErrorHandler(t *testing.T) {
	h := handler("whsec_test", WithErrorHandler(func(w http.ResponseWriter, _ *http.Request, err error) {
		w.WriteHeader(http.StatusTeapot)
	}))
	if rec := do(h, "bad"); rec.Code != http.StatusTeapot {
		t.Fatal(rec.Code)
	}
}

func TestEventFromEmptyContext(t *testing.T) {
	if _, ok := EventFrom[testEvent](httptest.NewRequest(http.MethodGet, "/", nil).Context()); ok {
		t.Fatal("unexpected event")
	}
}
