<p align="center"><img src="docs/presentation/images/banner-en.png" alt="HiTechCloud Go Core: Shared configuration and webhook middleware for the HiTechCloud Go web modules"></p>

# HiTechCloud Go Core

**English** · [Tiếng Việt](README.vi.md)

Base library behind the `hitechcloud-<product>-go-web` modules. It loads settings from the environment, checks webhook signatures before a handler runs and shares an SDK client between handlers. Most applications get it through a product module; import it directly when you write an integration for another signed webhook. The root module needs Go 1.21 or newer and has no dependencies.

**Showcase**: [features, flow, components](docs/presentation/SHOWCASE.md) · **Overview deck**: [PowerPoint](docs/presentation/hitechcloud-go-core-en.pptx), [PDF](docs/presentation/hitechcloud-go-core-en.pdf)

<p align="center"><img src="docs/presentation/images/features-en.png" alt="What the library contains: LoadConfig; Webhook middleware; Generic events; Client in context; Separate adapters; JSON error answers"></p>

## How it works

<p align="center"><img src="docs/presentation/images/flow-en.png" alt="Read → Verify → Store the event → Call the handler"></p>

## Modules

[![CI](https://github.com/hitechcloudvn/hitechcloud-go-core/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-go-core/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

| Module | Import path | Contents |
| --- | --- | --- |
| root (net/http, no dependencies) | `github.com/hitechcloudvn/hitechcloud-go-core` | `LoadConfig`, `Verifier[E]`, `Webhook` middleware, `WithClient` / `ClientFrom` |
| Gin | `github.com/hitechcloudvn/hitechcloud-go-core/gin` | `hitechcloudgin.Webhook`, `Event`, `Client`, `ClientFrom` |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-go-core/echo` | `hitechcloudecho.Webhook`, `Event`, `Client`, `ClientFrom` |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-go-core/fiber` | `hitechcloudfiber.Webhook`, `Event`, `Client`, `ClientFrom` |

Each framework adapter is a separate Go module, so net/http applications never download Gin, Echo or Fiber. The library plays the same role as [`hitechcloud/laravel-core`](https://github.com/hitechcloudvn/hitechcloud-laravel-core) does for the Laravel packages.

Ready modules built on it: [Pay Connect](https://github.com/hitechcloudvn/hitechcloud-payconnect-go-web), [Registrar](https://github.com/hitechcloudvn/hitechcloud-registrar-go-web), [Sender](https://github.com/hitechcloudvn/hitechcloud-sender-go-web), [Status Page](https://github.com/hitechcloudvn/hitechcloud-status-page-go-web).

## Installation

```bash
go get github.com/hitechcloudvn/hitechcloud-go-core@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-go-core/gin@v0.1.0    # or /echo, /fiber
```

The root module needs Go 1.21+; the adapters follow the Go version required by their framework.

## Configuration

`LoadConfig("HITECHCLOUD_SENDER", opts...)` reads, for every value, the environment variable first, then the optional `Source` (for example decoded from your configuration file), then the default:

| Variable | Default |
| --- | --- |
| `<PREFIX>_URL` | `https://api.hitechcloud.vn/api` (User API) or the product's own base URL (`WithDefaultBaseURL`); `https://ote.hitechcloud.vn/api` in the OTE environment |
| `<PREFIX>_KEY`, `<PREFIX>_SECRET` | empty |
| `<PREFIX>_WEBHOOK_SECRET` | empty (webhook requests then answer 500 `webhook_secret_not_configured`) |
| `<PREFIX>_TIMEOUT` | 30 (seconds) |
| `<PREFIX>_MAX_RETRIES` | 3 |
| `<PREFIX>_ENVIRONMENT`, then `HITECHCLOUD_ENVIRONMENT` | `production` (or `ote`) |

```go
cfg, err := hitechcloud.LoadConfig("HITECHCLOUD_SENDER",
	hitechcloud.WithDefaultBaseURL("https://api-sender.hitechcloud.vn/v1"),
	hitechcloud.WithOTEBaseURL(""), // this product has no OTE environment
)
```

`cfg.String()` and `%v` never print secrets.

## Webhooks with net/http

```go
mux.Handle("/webhooks", hitechcloud.WebhookHandler(verifier,
	func(w http.ResponseWriter, r *http.Request, event MyEvent) {
		// only reached for correctly signed deliveries
	}))
```

`Webhook(verifier)` is the plain middleware form (`func(http.Handler) http.Handler`); read the event with `hitechcloud.EventFrom[MyEvent](r.Context())`. The middleware reads the raw body (2 MiB limit, `WithMaxBodyBytes`), restores it for the next handler and answers JSON on failure:

| Status | `error` | When |
| --- | --- | --- |
| 401 | `invalid_signature` | the verifier returned an error |
| 500 | `webhook_secret_not_configured` | the verifier returned `ErrNotConfigured` |
| 413 / 400 | `invalid_body` | the body is too large or could not be read |

## Gin, Echo, Fiber

```go
// Gin
r.POST("/webhooks", hitechcloudgin.Webhook(verifier), func(c *gin.Context) {
	event, _ := hitechcloudgin.Event[MyEvent](c)
})

// Echo v5
e.POST("/webhooks", handler, hitechcloudecho.Webhook(verifier))

// Fiber v3
app.Post("/webhooks", hitechcloudfiber.Webhook(verifier), handler)
```

## Sharing a client

```go
handler = hitechcloud.ClientMiddleware(client)(handler)   // net/http
r.Use(hitechcloudgin.Client(client))                      // Gin (echo/fiber: same name)

c, ok := hitechcloud.ClientFrom[*sender.Client](r.Context())
```

## Writing a verifier

```go
type MyVerifier struct{ Secret string }

func (v MyVerifier) Verify(payload []byte, h http.Header) (map[string]interface{}, error) {
	if v.Secret == "" {
		return nil, hitechcloud.ErrNotConfigured
	}
	event, err := productsdk.VerifyWebhook(payload, h, v.Secret, productsdk.DefaultWebhookTolerance, time.Now())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", hitechcloud.ErrInvalidSignature, err)
	}
	return event, nil
}
```

## Examples

```bash
EXAMPLE_WEBHOOK_SECRET=change-me go run ./examples/nethttp
cd gin && EXAMPLE_WEBHOOK_SECRET=change-me go run ./example     # also echo/, fiber/
```

## Development

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
golangci-lint run ./...
```

Releases tag every module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`.

## License

MIT, see [LICENSE](LICENSE).

## Project documents

[License](LICENSE) · [Security policy](SECURITY.md) · [Contributing](CONTRIBUTING.md) · [Code of conduct](CODE_OF_CONDUCT.md) · [Support](SUPPORT.md) · [Changelog](CHANGELOG.md)
