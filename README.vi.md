<p align="center"><img src="docs/presentation/images/banner-vi.png" alt="HiTechCloud Go Core: Cấu hình và middleware webhook dùng chung cho các module web Go của HiTechCloud"></p>

# HiTechCloud Go Core

[English](README.md) · **Tiếng Việt**

Thư viện nền của các module `hitechcloud-<sản phẩm>-go-web`. Thư viện đọc cấu hình từ biến môi trường, kiểm chữ ký webhook trước khi handler chạy và chia sẻ client SDK giữa các handler. Phần lớn ứng dụng dùng gián tiếp qua module sản phẩm; chỉ import trực tiếp khi bạn tự viết tích hợp cho một webhook có ký khác. Module gốc cần Go 1.21 trở lên và không có phụ thuộc.

**Showcase**: [tính năng, luồng xử lý, thành phần](docs/presentation/SHOWCASE.vi.md) · **Bài giới thiệu**: [PowerPoint](docs/presentation/hitechcloud-go-core-vi.pptx), [PDF](docs/presentation/hitechcloud-go-core-vi.pdf)

<p align="center"><img src="docs/presentation/images/features-vi.png" alt="Thư viện có gì: LoadConfig; Middleware webhook; Sự kiện generic; Client trong context; Adapter tách riêng; Trả lỗi dạng JSON"></p>

## Cách hoạt động

<p align="center"><img src="docs/presentation/images/flow-vi.png" alt="Đọc → Kiểm tra → Lưu sự kiện → Gọi handler"></p>

## Các module

[![CI](https://github.com/hitechcloudvn/hitechcloud-go-core/actions/workflows/ci.yml/badge.svg)](https://github.com/hitechcloudvn/hitechcloud-go-core/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

| Module | Đường dẫn import | Nội dung |
| --- | --- | --- |
| gốc (net/http, không phụ thuộc ngoài) | `github.com/hitechcloudvn/hitechcloud-go-core` | `LoadConfig`, `Verifier[E]`, middleware `Webhook`, `WithClient` / `ClientFrom` |
| Gin | `github.com/hitechcloudvn/hitechcloud-go-core/gin` | `hitechcloudgin.Webhook`, `Event`, `Client`, `ClientFrom` |
| Echo v5 | `github.com/hitechcloudvn/hitechcloud-go-core/echo` | `hitechcloudecho.Webhook`, `Event`, `Client`, `ClientFrom` |
| Fiber v3 | `github.com/hitechcloudvn/hitechcloud-go-core/fiber` | `hitechcloudfiber.Webhook`, `Event`, `Client`, `ClientFrom` |

Mỗi adapter framework là một module Go riêng, nên ứng dụng chỉ dùng net/http không phải tải Gin, Echo hay Fiber. Thư viện có vai trò giống [`hitechcloud/laravel-core`](https://github.com/hitechcloudvn/hitechcloud-laravel-core) với các gói Laravel.

Các module có sẵn xây trên thư viện này: [Pay Connect](https://github.com/hitechcloudvn/hitechcloud-payconnect-go-web), [Registrar](https://github.com/hitechcloudvn/hitechcloud-registrar-go-web), [Sender](https://github.com/hitechcloudvn/hitechcloud-sender-go-web), [Status Page](https://github.com/hitechcloudvn/hitechcloud-status-page-go-web).

## Cài đặt

```bash
go get github.com/hitechcloudvn/hitechcloud-go-core@v0.1.0
go get github.com/hitechcloudvn/hitechcloud-go-core/gin@v0.1.0    # hoặc /echo, /fiber
```

Module gốc cần Go 1.21 trở lên; các adapter theo phiên bản Go mà framework tương ứng yêu cầu.

## Cấu hình

`LoadConfig("HITECHCLOUD_SENDER", opts...)` đọc mỗi giá trị theo thứ tự: biến môi trường, rồi `Source` (ví dụ giải mã từ tệp cấu hình của bạn), rồi giá trị mặc định:

| Biến | Mặc định |
| --- | --- |
| `<PREFIX>_URL` | `https://api.hitechcloud.vn/api` (User API) hoặc địa chỉ API riêng của sản phẩm (`WithDefaultBaseURL`); `https://ote.hitechcloud.vn/api` ở môi trường OTE |
| `<PREFIX>_KEY`, `<PREFIX>_SECRET` | rỗng |
| `<PREFIX>_WEBHOOK_SECRET` | rỗng (khi đó webhook trả 500 `webhook_secret_not_configured`) |
| `<PREFIX>_TIMEOUT` | 30 (giây) |
| `<PREFIX>_MAX_RETRIES` | 3 |
| `<PREFIX>_ENVIRONMENT`, sau đó `HITECHCLOUD_ENVIRONMENT` | `production` (hoặc `ote`) |

```go
cfg, err := hitechcloud.LoadConfig("HITECHCLOUD_SENDER",
	hitechcloud.WithDefaultBaseURL("https://api-sender.hitechcloud.vn/v1"),
	hitechcloud.WithOTEBaseURL(""), // sản phẩm này không có môi trường OTE
)
```

`cfg.String()` và `%v` không bao giờ in khoá bí mật.

## Webhook với net/http

```go
mux.Handle("/webhooks", hitechcloud.WebhookHandler(verifier,
	func(w http.ResponseWriter, r *http.Request, event MyEvent) {
		// chỉ chạy khi chữ ký hợp lệ
	}))
```

`Webhook(verifier)` là dạng middleware thuần (`func(http.Handler) http.Handler`); lấy sự kiện bằng `hitechcloud.EventFrom[MyEvent](r.Context())`. Middleware đọc nguyên văn body (giới hạn 2 MiB, đổi bằng `WithMaxBodyBytes`), trả lại body cho handler sau và trả JSON khi lỗi:

| Mã | `error` | Khi nào |
| --- | --- | --- |
| 401 | `invalid_signature` | verifier trả lỗi |
| 500 | `webhook_secret_not_configured` | verifier trả `ErrNotConfigured` |
| 413 / 400 | `invalid_body` | body quá lớn hoặc không đọc được |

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

## Dùng chung client

```go
handler = hitechcloud.ClientMiddleware(client)(handler)   // net/http
r.Use(hitechcloudgin.Client(client))                      // Gin (echo/fiber: cùng tên)

c, ok := hitechcloud.ClientFrom[*sender.Client](r.Context())
```

## Tự viết verifier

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

## Ví dụ

```bash
EXAMPLE_WEBHOOK_SECRET=change-me go run ./examples/nethttp
cd gin && EXAMPLE_WEBHOOK_SECRET=change-me go run ./example     # tương tự echo/, fiber/
```

## Phát triển

```bash
for m in . gin echo fiber; do (cd $m && gofmt -l . && go vet ./... && go test -race ./...); done
golangci-lint run ./...
```

Mỗi bản phát hành gắn tag cho mọi module: `v0.1.0`, `gin/v0.1.0`, `echo/v0.1.0`, `fiber/v0.1.0`.

## Giấy phép

MIT, xem [LICENSE](LICENSE).

## Tài liệu dự án

[Giấy phép](LICENSE) · [Chính sách bảo mật](SECURITY.md) · [Đóng góp](CONTRIBUTING.md) · [Quy tắc ứng xử](CODE_OF_CONDUCT.md) · [Hỗ trợ](SUPPORT.md) · [Nhật ký thay đổi](CHANGELOG.md)
