package hitechcloud_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
)

func ExampleWebhook() {
	verifier := hitechcloud.VerifierFunc[string](func(payload []byte, h http.Header) (string, error) {
		if h.Get("X-Example-Token") != "change-me" {
			return "", hitechcloud.ErrInvalidSignature
		}
		return string(payload), nil
	})
	mux := http.NewServeMux()
	mux.Handle("/webhooks", hitechcloud.Webhook(verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		event, _ := hitechcloud.EventFrom[string](r.Context())
		fmt.Println("event:", event)
	})))

	req := httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(`{"event":"ping"}`))
	req.Header.Set("X-Example-Token", "change-me")
	mux.ServeHTTP(httptest.NewRecorder(), req)

	bad := httptest.NewRecorder()
	mux.ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(`{}`)))
	fmt.Println(bad.Code, strings.TrimSpace(bad.Body.String()))
	// Output:
	// event: {"event":"ping"}
	// 401 {"ok":false,"error":"invalid_signature","message":"hitechcloud: invalid webhook signature"}
}
