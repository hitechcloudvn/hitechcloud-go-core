// Command example is a minimal Gin server verifying webhooks with a custom verifier.
//
//	EXAMPLE_WEBHOOK_SECRET=change-me go run ./example
//
// Then POST a JSON body to http://localhost:8080/webhooks with the header X-Example-Token set to the same value.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
	hitechcloudgin "github.com/hitechcloudvn/hitechcloud-go-core/gin"
)

func main() {
	token := os.Getenv("EXAMPLE_WEBHOOK_SECRET")
	verifier := hitechcloud.VerifierFunc[string](func(payload []byte, h http.Header) (string, error) {
		if token == "" {
			return "", hitechcloud.ErrNotConfigured
		}
		if h.Get("X-Example-Token") != token {
			return "", hitechcloud.ErrInvalidSignature
		}
		return string(payload), nil
	})

	r := gin.Default()
	r.POST("/webhooks", hitechcloudgin.Webhook(verifier), func(c *gin.Context) {
		event, _ := hitechcloudgin.Event[string](c)
		log.Printf("received %s", event)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	log.Fatal(r.Run(":8080"))
}
