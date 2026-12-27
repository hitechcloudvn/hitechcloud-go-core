// Command example is a minimal Echo server verifying webhooks with a custom verifier.
//
//	EXAMPLE_WEBHOOK_SECRET=change-me go run ./example
//
// Then POST a JSON body to http://localhost:8080/webhooks with the header X-Example-Token set to the same value.
package main

import (
	"log"
	"net/http"
	"os"

	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
	hitechcloudecho "github.com/hitechcloudvn/hitechcloud-go-core/echo"
	"github.com/labstack/echo/v5"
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

	e := echo.New()
	e.POST("/webhooks", func(c *echo.Context) error {
		event, _ := hitechcloudecho.Event[string](c)
		log.Printf("received %s", event)
		return c.JSON(http.StatusOK, map[string]bool{"ok": true})
	}, hitechcloudecho.Webhook(verifier))
	if err := e.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
