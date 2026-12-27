package hitechcloudfiber_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
	hitechcloudfiber "github.com/hitechcloudvn/hitechcloud-go-core/fiber"
)

const body = `{"event":"test.event"}`

var validSig = fmt.Sprintf("sig-%d", len(body))

type event struct {
	Event string `json:"event"`
}

type fakeClient struct{ name string }

func verifier(secret string) hitechcloud.Verifier[event] {
	return hitechcloud.VerifierFunc[event](func(p []byte, h http.Header) (event, error) {
		var e event
		if secret == "" {
			return e, hitechcloud.ErrNotConfigured
		}
		if h.Get("X-Test-Signature") != fmt.Sprintf("sig-%d", len(p)) {
			return e, hitechcloud.ErrInvalidSignature
		}
		return e, json.Unmarshal(p, &e)
	})
}

func app(secret string, opts ...hitechcloud.Option) *fiber.App {
	a := fiber.New()
	a.Use(hitechcloudfiber.Client(&fakeClient{name: "fake"}))
	a.Post("/webhook", hitechcloudfiber.Webhook(verifier(secret), opts...), func(c fiber.Ctx) error {
		ev, ok := hitechcloudfiber.Event[event](c)
		cl, ok2 := hitechcloudfiber.ClientFrom[*fakeClient](c)
		fromCtx, ok3 := hitechcloud.EventFrom[event](c.Context())
		if !ok || !ok2 || !ok3 || fromCtx != ev {
			return c.SendStatus(http.StatusInternalServerError)
		}
		return c.SendString(ev.Event + "/" + cl.name)
	})
	return a
}

func send(t *testing.T, a *fiber.App, sig string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	if sig != "" {
		req.Header.Set("X-Test-Signature", sig)
	}
	resp, err := a.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func errorCode(t *testing.T, b string) string {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(b), &m); err != nil {
		t.Fatalf("%v: %s", err, b)
	}
	if m["ok"] != false {
		t.Fatalf("ok = %v", m["ok"])
	}
	return m["error"].(string)
}

func TestAccepts(t *testing.T) {
	status, b := send(t, app("whsec_test"), validSig)
	if status != http.StatusOK || b != "test.event/fake" {
		t.Fatalf("%d %s", status, b)
	}
}

func TestRejects(t *testing.T) {
	for _, sig := range []string{"", "sig-0"} {
		status, b := send(t, app("whsec_test"), sig)
		if status != http.StatusUnauthorized || errorCode(t, b) != "invalid_signature" {
			t.Fatalf("%q: %d %s", sig, status, b)
		}
	}
}

func TestNotConfigured(t *testing.T) {
	status, b := send(t, app(""), validSig)
	if status != http.StatusInternalServerError || errorCode(t, b) != "webhook_secret_not_configured" {
		t.Fatalf("%d %s", status, b)
	}
}

func TestBodyLimit(t *testing.T) {
	status, b := send(t, app("whsec_test", hitechcloud.WithMaxBodyBytes(4)), validSig)
	if status != http.StatusRequestEntityTooLarge || errorCode(t, b) != "invalid_body" {
		t.Fatalf("%d %s", status, b)
	}
}
