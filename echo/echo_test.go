package hitechcloudecho_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
	hitechcloudecho "github.com/hitechcloudvn/hitechcloud-go-core/echo"
	"github.com/labstack/echo/v5"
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

func router(secret string, opts ...hitechcloud.Option) *echo.Echo {
	e := echo.New()
	e.Use(hitechcloudecho.Client(&fakeClient{name: "fake"}))
	e.POST("/webhook", func(c *echo.Context) error {
		ev, ok := hitechcloudecho.Event[event](c)
		cl, ok2 := hitechcloudecho.ClientFrom[*fakeClient](c)
		stored, _ := c.Get(hitechcloudecho.EventKey).(event)
		if !ok || !ok2 || stored != ev {
			return c.NoContent(http.StatusInternalServerError)
		}
		return c.String(http.StatusOK, ev.Event+"/"+cl.name)
	}, hitechcloudecho.Webhook(verifier(secret), opts...))
	return e
}

func send(r http.Handler, sig string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	if sig != "" {
		req.Header.Set("X-Test-Signature", sig)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var b map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("%v: %s", err, rec.Body.String())
	}
	if b["ok"] != false {
		t.Fatalf("ok = %v", b["ok"])
	}
	return b["error"].(string)
}

func TestAccepts(t *testing.T) {
	rec := send(router("whsec_test"), validSig)
	if rec.Code != http.StatusOK || rec.Body.String() != "test.event/fake" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestRejects(t *testing.T) {
	for _, sig := range []string{"", "sig-0"} {
		rec := send(router("whsec_test"), sig)
		if rec.Code != http.StatusUnauthorized || errorCode(t, rec) != "invalid_signature" {
			t.Fatalf("%q: %d %s", sig, rec.Code, rec.Body.String())
		}
	}
}

func TestNotConfigured(t *testing.T) {
	rec := send(router(""), validSig)
	if rec.Code != http.StatusInternalServerError || errorCode(t, rec) != "webhook_secret_not_configured" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestBodyLimit(t *testing.T) {
	rec := send(router("whsec_test", hitechcloud.WithMaxBodyBytes(4)), validSig)
	if rec.Code != http.StatusRequestEntityTooLarge || errorCode(t, rec) != "invalid_body" {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
