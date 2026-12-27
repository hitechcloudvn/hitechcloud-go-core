// Package hitechcloudecho adapts the HiTechCloud webhook verification and client injection to Echo v5.
package hitechcloudecho

import (
	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
	"github.com/labstack/echo/v5"
)

// EventKey is the echo.Context key of the verified event.
const EventKey = "hitechcloud.webhook"

// Webhook verifies the request with v. On success the event is stored in the request context (Event) and
// under EventKey; on failure it answers the JSON rejection (401 invalid_signature, 500 when no secret is
// configured, 413 when the body is too large) without calling the handler.
func Webhook[E any](v hitechcloud.Verifier[E], opts ...hitechcloud.Option) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			r := c.Request()
			event, err := hitechcloud.ReadAndVerify(v, c.Response(), r, opts...)
			if err != nil {
				rej := hitechcloud.Reject(err)
				return c.JSON(rej.Status, rej)
			}
			c.Set(EventKey, event)
			c.SetRequest(r.WithContext(hitechcloud.WithEvent(r.Context(), event)))
			return next(c)
		}
	}
}

// Event returns the event verified by Webhook.
func Event[E any](c *echo.Context) (E, bool) {
	return hitechcloud.EventFrom[E](c.Request().Context())
}

// Client injects client into every request context.
func Client[C any](client C) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			r := c.Request()
			c.SetRequest(r.WithContext(hitechcloud.WithClient(r.Context(), client)))
			return next(c)
		}
	}
}

// ClientFrom returns the client injected by Client.
func ClientFrom[C any](c *echo.Context) (C, bool) {
	return hitechcloud.ClientFrom[C](c.Request().Context())
}
