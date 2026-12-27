// Command nethttp is a minimal net/http server verifying webhooks with a custom verifier.
//
//	EXAMPLE_WEBHOOK_SECRET=change-me go run ./examples/nethttp
//
// Then POST a JSON body to http://localhost:8080/webhooks with the header X-Example-Token set to the same value.
//
// Product modules (hitechcloud-<product>-go-web) ship real signature verifiers; this one compares a token.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
)

type event map[string]interface{}

func main() {
	token := os.Getenv("EXAMPLE_WEBHOOK_SECRET")
	verifier := hitechcloud.VerifierFunc[event](func(payload []byte, h http.Header) (event, error) {
		if token == "" {
			return nil, hitechcloud.ErrNotConfigured
		}
		if h.Get("X-Example-Token") != token {
			return nil, hitechcloud.ErrInvalidSignature
		}
		var e event
		if err := json.Unmarshal(payload, &e); err != nil {
			return nil, fmt.Errorf("%w: %w", hitechcloud.ErrInvalidSignature, err)
		}
		return e, nil
	})

	mux := http.NewServeMux()
	mux.Handle("/webhooks", hitechcloud.WebhookHandler(verifier, func(w http.ResponseWriter, _ *http.Request, e event) {
		log.Printf("received %v", e)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}
