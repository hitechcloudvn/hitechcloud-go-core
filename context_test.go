package hitechcloud

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeClient struct{ name string }

func TestClientMiddleware(t *testing.T) {
	h := ClientMiddleware(&fakeClient{name: "fake"})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := ClientFrom[*fakeClient](r.Context())
		if !ok {
			t.Error("client missing")
			return
		}
		_, _ = w.Write([]byte(c.name))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Body.String() != "fake" {
		t.Fatal(rec.Body.String())
	}
}

func TestClientTypesAreDistinct(t *testing.T) {
	ctx := WithClient(context.Background(), &fakeClient{name: "a"})
	if _, ok := ClientFrom[*http.Client](ctx); ok {
		t.Fatal("wrong type returned")
	}
	if MustClientFrom[*fakeClient](ctx).name != "a" {
		t.Fatal("wrong client")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	MustClientFrom[*http.Client](ctx)
}
