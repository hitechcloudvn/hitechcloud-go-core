// Package hitechcloudfiber adapts the HiTechCloud webhook verification and client injection to Fiber v3.
package hitechcloudfiber

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
)

type eventKey struct{}

type clientKey struct{}

// Headers converts the request headers of c to http.Header (canonical names).
func Headers(c fiber.Ctx) http.Header {
	h := http.Header{}
	for name, values := range c.GetReqHeaders() {
		for _, v := range values {
			h.Add(name, v)
		}
	}
	return h
}

// Webhook verifies the raw request body with v. On success the event is stored in c.Context() and the
// locals (Event); on failure it answers the JSON rejection (401 invalid_signature, 500 when no secret is
// configured, 413 when the body exceeds the limit) without calling the next handler. Fiber's own BodyLimit
// (4 MiB by default) applies first.
func Webhook[E any](v hitechcloud.Verifier[E], opts ...hitechcloud.Option) fiber.Handler {
	limit := hitechcloud.MaxBodyBytes(opts...)
	return func(c fiber.Ctx) error {
		body := c.BodyRaw()
		var (
			event E
			err   error
		)
		if limit > 0 && int64(len(body)) > limit {
			err = &http.MaxBytesError{Limit: limit}
		} else {
			event, err = v.Verify(body, Headers(c))
		}
		if err != nil {
			rej := hitechcloud.Reject(err)
			return c.Status(rej.Status).JSON(rej)
		}
		c.Locals(eventKey{}, event)
		c.SetContext(hitechcloud.WithEvent(c.Context(), event))
		return c.Next()
	}
}

// Event returns the event verified by Webhook.
func Event[E any](c fiber.Ctx) (E, bool) {
	e, ok := c.Locals(eventKey{}).(E)
	return e, ok
}

// Client stores client in the locals and in c.Context() of every request.
func Client[C any](client C) fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Locals(clientKey{}, client)
		c.SetContext(hitechcloud.WithClient(c.Context(), client))
		return c.Next()
	}
}

// ClientFrom returns the client stored by Client.
func ClientFrom[C any](c fiber.Ctx) (C, bool) {
	cl, ok := c.Locals(clientKey{}).(C)
	return cl, ok
}
