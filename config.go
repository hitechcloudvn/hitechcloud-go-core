package hitechcloud

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Defaults shared by every product integration.
const (
	// UserAPIBaseURL is the default base URL of the HiTechCloud User API.
	UserAPIBaseURL = "https://api.hitechcloud.vn/api"
	// OTEBaseURL is the base URL of the OTE (test) environment of the User API.
	OTEBaseURL = "https://ote.hitechcloud.vn/api"
	// DefaultTimeout is the default request timeout.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxRetries is the default number of retries.
	DefaultMaxRetries = 3
	// EnvEnvironment selects production or ote for every product.
	EnvEnvironment = "HITECHCLOUD_ENVIRONMENT"
)

// ErrConfig is wrapped by every configuration error.
var ErrConfig = errors.New("hitechcloud: configuration error")

func configErr(format string, args ...interface{}) error {
	return fmt.Errorf("%w: %s", ErrConfig, fmt.Sprintf(format, args...))
}

// Environment is production or ote.
type Environment string

// Environments.
const (
	Production Environment = "production"
	OTE        Environment = "ote"
)

// ParseEnvironment accepts production/prod/live and ote/sandbox/test (case-insensitive).
func ParseEnvironment(value string) (Environment, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "production", "prod", "live":
		return Production, nil
	case "ote", "sandbox", "test":
		return OTE, nil
	}
	return "", configErr("unknown environment %q (expected production or ote)", value)
}

// EnvPrefixFor returns the standard prefix of a product key: "status-page" -> "HITECHCLOUD_STATUS_PAGE".
func EnvPrefixFor(productKey string) string {
	var b strings.Builder
	b.WriteString("HITECHCLOUD_")
	for _, r := range productKey {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r - 'a' + 'A')
		case (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	return b.String()
}

// Source holds optional values from a configuration file; environment variables override them.
type Source struct {
	BaseURL        string  `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	APIKey         string  `json:"api_key,omitempty" yaml:"api_key,omitempty"`
	APISecret      string  `json:"api_secret,omitempty" yaml:"api_secret,omitempty"`
	WebhookSecret  string  `json:"webhook_secret,omitempty" yaml:"webhook_secret,omitempty"`
	TimeoutSeconds float64 `json:"timeout_secs,omitempty" yaml:"timeout_secs,omitempty"`
	MaxRetries     *int    `json:"max_retries,omitempty" yaml:"max_retries,omitempty"`
	Environment    string  `json:"environment,omitempty" yaml:"environment,omitempty"`
}

// Config is the resolved configuration of one product integration.
type Config struct {
	EnvPrefix     string
	Environment   Environment
	BaseURL       string // without trailing slash
	APIKey        string // <PREFIX>_KEY
	APISecret     string // <PREFIX>_SECRET
	WebhookSecret string // <PREFIX>_WEBHOOK_SECRET
	Timeout       time.Duration
	MaxRetries    int
}

// String describes the configuration without secrets.
func (c Config) String() string {
	set := func(v string) string {
		if v == "" {
			return "unset"
		}
		return "set"
	}
	return fmt.Sprintf("Config{EnvPrefix: %s, Environment: %s, BaseURL: %s, APIKey: %s, APISecret: %s, WebhookSecret: %s, Timeout: %s, MaxRetries: %d}",
		c.EnvPrefix, c.Environment, c.BaseURL, set(c.APIKey), set(c.APISecret), set(c.WebhookSecret), c.Timeout, c.MaxRetries)
}

// GoString keeps secrets out of %#v output.
func (c Config) GoString() string { return c.String() }

// EnvName returns the full variable name: EnvName("KEY") -> "HITECHCLOUD_SENDER_KEY".
func (c Config) EnvName(suffix string) string { return c.EnvPrefix + "_" + suffix }

// RequireWebhookSecret returns the webhook secret or ErrNotConfigured.
func (c Config) RequireWebhookSecret() (string, error) {
	if c.WebhookSecret == "" {
		return "", ErrNotConfigured
	}
	return c.WebhookSecret, nil
}

// IsOTE reports whether the OTE environment is selected.
func (c Config) IsOTE() bool { return c.Environment == OTE }

type loader struct {
	defaultBaseURL string
	oteBaseURL     string
	source         Source
	lookup         func(string) (string, bool)
}

// LoadOption customises LoadConfig.
type LoadOption func(*loader)

// WithDefaultBaseURL sets the production base URL used when nothing else is configured.
func WithDefaultBaseURL(url string) LoadOption { return func(l *loader) { l.defaultBaseURL = url } }

// WithOTEBaseURL sets the OTE base URL; "" means the product has no OTE environment.
func WithOTEBaseURL(url string) LoadOption { return func(l *loader) { l.oteBaseURL = url } }

// WithSource adds values from a configuration file.
func WithSource(s Source) LoadOption { return func(l *loader) { l.source = s } }

// WithLookup replaces os.LookupEnv (tests, secret managers).
func WithLookup(f func(string) (string, bool)) LoadOption { return func(l *loader) { l.lookup = f } }

// LoadConfig resolves the configuration of a prefix such as "HITECHCLOUD_SENDER". Every value comes from the
// environment variable <PREFIX>_<NAME> first, then the Source, then the default.
func LoadConfig(prefix string, opts ...LoadOption) (Config, error) {
	l := &loader{defaultBaseURL: UserAPIBaseURL, oteBaseURL: OTEBaseURL, lookup: os.LookupEnv}
	for _, o := range opts {
		o(l)
	}
	prefix = strings.TrimRight(prefix, "_")
	get := func(name string) string {
		v, _ := l.lookup(name)
		return strings.TrimSpace(v)
	}
	first := func(values ...string) string {
		for _, v := range values {
			if v = strings.TrimSpace(v); v != "" {
				return v
			}
		}
		return ""
	}
	c := Config{EnvPrefix: prefix, Timeout: DefaultTimeout, MaxRetries: DefaultMaxRetries}
	env, err := ParseEnvironment(first(get(prefix+"_ENVIRONMENT"), get(EnvEnvironment), l.source.Environment))
	if err != nil {
		return Config{}, err
	}
	c.Environment = env
	base := first(get(prefix+"_URL"), l.source.BaseURL)
	if base == "" {
		base = l.defaultBaseURL
		if env == OTE {
			if l.oteBaseURL == "" {
				return Config{}, configErr("%s has no OTE environment; set %s_URL", prefix, prefix)
			}
			base = l.oteBaseURL
		}
	}
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	lower := strings.ToLower(base)
	validHTTPS := strings.HasPrefix(lower, "https://") && len(base) > len("https://")
	validHTTP := strings.HasPrefix(lower, "http://") && len(base) > len("http://")
	if !validHTTPS && !validHTTP {
		return Config{}, configErr("base URL must start with http:// or https://: %q", base)
	}
	c.BaseURL = base
	c.APIKey = first(get(prefix+"_KEY"), l.source.APIKey)
	c.APISecret = first(get(prefix+"_SECRET"), l.source.APISecret)
	c.WebhookSecret = first(get(prefix+"_WEBHOOK_SECRET"), l.source.WebhookSecret)
	if v := get(prefix + "_TIMEOUT"); v != "" {
		secs, err := strconv.ParseFloat(v, 64)
		if err != nil || secs <= 0 {
			return Config{}, configErr("%s_TIMEOUT must be a positive number of seconds", prefix)
		}
		c.Timeout = time.Duration(secs * float64(time.Second))
	} else if l.source.TimeoutSeconds != 0 {
		if l.source.TimeoutSeconds < 0 {
			return Config{}, configErr("timeout_secs must be positive")
		}
		c.Timeout = time.Duration(l.source.TimeoutSeconds * float64(time.Second))
	}
	if v := get(prefix + "_MAX_RETRIES"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return Config{}, configErr("%s_MAX_RETRIES must be a non-negative integer", prefix)
		}
		c.MaxRetries = n
	} else if l.source.MaxRetries != nil {
		c.MaxRetries = *l.source.MaxRetries
	}
	return c, nil
}
