package hitechcloud

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func env(pairs map[string]string) LoadOption {
	return WithLookup(func(name string) (string, bool) {
		v, ok := pairs[name]
		return v, ok
	})
}

func TestDefaults(t *testing.T) {
	c, err := LoadConfig("HITECHCLOUD_TEST", env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.BaseURL != UserAPIBaseURL || c.Environment != Production || c.Timeout != DefaultTimeout || c.MaxRetries != DefaultMaxRetries {
		t.Fatalf("unexpected defaults: %v", c)
	}
	if _, err := c.RequireWebhookSecret(); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("want ErrNotConfigured, got %v", err)
	}
}

func TestPrefixedVariables(t *testing.T) {
	c, err := LoadConfig("HITECHCLOUD_TEST_", env(map[string]string{
		"HITECHCLOUD_TEST_URL":            "https://example.test/v1/",
		"HITECHCLOUD_TEST_KEY":            "key",
		"HITECHCLOUD_TEST_SECRET":         "secret",
		"HITECHCLOUD_TEST_WEBHOOK_SECRET": "whsec_test",
		"HITECHCLOUD_TEST_TIMEOUT":        "2.5",
		"HITECHCLOUD_TEST_MAX_RETRIES":    "0",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.EnvPrefix != "HITECHCLOUD_TEST" || c.BaseURL != "https://example.test/v1" || c.APIKey != "key" || c.APISecret != "secret" {
		t.Fatalf("unexpected: %v", c)
	}
	if s, _ := c.RequireWebhookSecret(); s != "whsec_test" {
		t.Fatalf("webhook secret %q", s)
	}
	if c.Timeout != 2500*time.Millisecond || c.MaxRetries != 0 {
		t.Fatalf("timeout/retries: %v %d", c.Timeout, c.MaxRetries)
	}
	if c.EnvName("KEY") != "HITECHCLOUD_TEST_KEY" {
		t.Fatal(c.EnvName("KEY"))
	}
	for _, s := range []string{c.String(), c.GoString()} {
		if strings.Contains(s, "whsec_test") || strings.Contains(s, "secret,") {
			t.Fatalf("secret leaked: %s", s)
		}
	}
}

func TestOTE(t *testing.T) {
	c, err := LoadConfig("HITECHCLOUD_TEST", env(map[string]string{"HITECHCLOUD_ENVIRONMENT": "ote"}))
	if err != nil {
		t.Fatal(err)
	}
	if !c.IsOTE() || c.BaseURL != OTEBaseURL {
		t.Fatalf("unexpected: %v", c)
	}
	_, err = LoadConfig("HITECHCLOUD_TEST", WithDefaultBaseURL("https://product.example.test"), WithOTEBaseURL(""),
		env(map[string]string{"HITECHCLOUD_TEST_ENVIRONMENT": "ote"}))
	if !errors.Is(err, ErrConfig) || !strings.Contains(err.Error(), "no OTE environment") {
		t.Fatalf("want OTE error, got %v", err)
	}
}

func TestSourceAndProductDefault(t *testing.T) {
	retries := 1
	c, err := LoadConfig("HITECHCLOUD_TEST",
		WithDefaultBaseURL("https://product.example.test/v1"),
		WithSource(Source{APIKey: "from-file", TimeoutSeconds: 5, MaxRetries: &retries}),
		env(map[string]string{"HITECHCLOUD_TEST_KEY": "from-env"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.BaseURL != "https://product.example.test/v1" || c.APIKey != "from-env" || c.Timeout != 5*time.Second || c.MaxRetries != 1 {
		t.Fatalf("unexpected: %v", c)
	}
}

func TestBadValues(t *testing.T) {
	for name, value := range map[string]string{
		"HITECHCLOUD_TEST_URL":         "ftp://example.test",
		"HITECHCLOUD_TEST_TIMEOUT":     "soon",
		"HITECHCLOUD_TEST_MAX_RETRIES": "-1",
		"HITECHCLOUD_TEST_ENVIRONMENT": "staging",
	} {
		if _, err := LoadConfig("HITECHCLOUD_TEST", env(map[string]string{name: value})); !errors.Is(err, ErrConfig) {
			t.Errorf("%s=%s: want ErrConfig, got %v", name, value, err)
		}
	}
}

func TestEnvPrefixFor(t *testing.T) {
	if got := EnvPrefixFor("status-page"); got != "HITECHCLOUD_STATUS_PAGE" {
		t.Fatal(got)
	}
}
