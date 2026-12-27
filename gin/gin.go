// Package hitechcloudgin adapts the HiTechCloud webhook verification and client injection to Gin.
package hitechcloudgin

import (
	"github.com/gin-gonic/gin"
	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
)

// EventKey is the gin.Context key of the verified event.
const EventKey = "hitechcloud.webhook"

// Webhook verifies the request with v. On success the event is stored in the request context (Event) and
// under EventKey; on failure the chain is aborted with the JSON rejection (401 invalid_signature, 500 when no
// secret is configured, 413 when the body is too large).
func Webhook[E any](v hitechcloud.Verifier[E], opts ...hitechcloud.Option) gin.HandlerFunc {
	return func(c *gin.Context) {
		event, err := hitechcloud.ReadAndVerify(v, c.Writer, c.Request, opts...)
		if err != nil {
			r := hitechcloud.Reject(err)
			c.AbortWithStatusJSON(r.Status, r)
			return
		}
		c.Set(EventKey, event)
		c.Request = c.Request.WithContext(hitechcloud.WithEvent(c.Request.Context(), event))
		c.Next()
	}
}

// Event returns the event verified by Webhook.
func Event[E any](c *gin.Context) (E, bool) {
	return hitechcloud.EventFrom[E](c.Request.Context())
}

// Client injects client into every request context.
func Client[C any](client C) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(hitechcloud.WithClient(c.Request.Context(), client))
		c.Next()
	}
}

// ClientFrom returns the client injected by Client.
func ClientFrom[C any](c *gin.Context) (C, bool) {
	return hitechcloud.ClientFrom[C](c.Request.Context())
}
