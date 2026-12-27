// Command example is a minimal Fiber server verifying webhooks with a custom verifier.
//
//	EXAMPLE_WEBHOOK_SECRET=change-me go run ./example
//
// Then POST a JSON body to http://localhost:8080/webhooks with the header X-Example-Token set to the same value.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v3"
	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
	hitechcloudfiber "github.com/hitechcloudvn/hitechcloud-go-core/fiber"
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

	app := fiber.New()
	app.Post("/webhooks", hitechcloudfiber.Webhook(verifier), func(c fiber.Ctx) error {
		event, _ := hitechcloudfiber.Event[string](c)
		log.Printf("received %s", event)
		return c.JSON(fiber.Map{"ok": true})
	})
	log.Fatal(app.Listen(":8080"))
}
