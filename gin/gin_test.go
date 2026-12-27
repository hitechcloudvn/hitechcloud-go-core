package hitechcloudgin_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	hitechcloud "github.com/hitechcloudvn/hitechcloud-go-core"
	hitechcloudgin "github.com/hitechcloudvn/hitechcloud-go-core/gin"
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

func router(secret string, opts ...hitechcloud.Option) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(hitechcloudgin.Client(&fakeClient{name: "fake"}))
	r.POST("/webhook", hitechcloudgin.Webhook(verifier(secret), opts...), func(c *gin.Context) {
		e, ok := hitechcloudgin.Event[event](c)
		cl, ok2 := hitechcloudgin.ClientFrom[*fakeClient](c)
		stored, _ := c.Get(hitechcloudgin.EventKey)
		if !ok || !ok2 || stored.(event) != e {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.String(http.StatusOK, e.Event+"/"+cl.name)
	})
	return r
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
