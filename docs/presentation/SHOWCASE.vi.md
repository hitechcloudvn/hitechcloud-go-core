<p align="center"><img src="images/banner-vi.png" alt="HiTechCloud Go Core"></p>

# Showcase: HiTechCloud Go Core

[English](SHOWCASE.md) · **Tiếng Việt** · [Về README](../../README.vi.md)

Cấu hình và middleware webhook dùng chung cho các module web Go của HiTechCloud.

Tải về: [PowerPoint](hitechcloud-go-core-vi.pptx) · [PDF](hitechcloud-go-core-vi.pdf)

## Một nền cho mọi module sản phẩm

| Trước đây | Với dự án này |
| --- | --- |
| Mỗi tích hợp đọc biến môi trường một kiểu | LoadConfig theo một thứ tự: biến môi trường, nguồn của bạn, mặc định |
| Cách kiểm webhook khác nhau giữa Gin, Echo và Fiber | Một interface Verifier dùng cho cả bốn framework |
| Secret lọt vào dòng log | Cấu hình in ra không bao giờ chứa secret |

## Thư viện có gì

<img src="images/features-vi.png" alt="LoadConfig; Middleware webhook; Sự kiện generic; Client trong context; Adapter tách riêng; Trả lỗi dạng JSON">

## Một yêu cầu có ký được xử lý ra sao

<img src="images/flow-vi.png" alt="Đọc → Kiểm tra → Lưu sự kiện → Gọi handler">

## Bốn module Go trong một kho mã

| Thành phần | Nhiệm vụ |
| --- | --- |
| hitechcloud-go-core | Module gốc cho net/http: cấu hình, verifier, middleware, client trong context |
| gin | Package adapter hitechcloudgin |
| echo | Package adapter hitechcloudecho cho Echo v5 |
| fiber | Package adapter hitechcloudfiber cho Fiber v3 |
| examples/nethttp | Máy chủ nhỏ có route webhook kiểm chữ ký |

## Dùng độc lập

1. Thêm module gốc, kèm một adapter nếu dùng framework
2. Viết Verifier cho webhook của bạn
3. Bọc handler bằng Webhook hoặc WebhookHandler

```bash
# in your go.mod folder
MOD=github.com/hitechcloudvn/hitechcloud-go-core
go get $MOD@v0.1.0
go get $MOD/gin@v0.1.0      # or /echo, /fiber

# run the example from a clone of this repository
export EXAMPLE_WEBHOOK_SECRET=change-me
go run ./examples/nethttp
```

## Điều cần biết

- **Thường không cần thêm trực tiếp.** Với Pay Connect, Registrar, Sender, Status Page hãy dùng sẵn các module go-web
- **Adapter cần Go mới hơn.** Gin, Echo v5 và Fiber v3 theo phiên bản Go mà framework yêu cầu
- **Tag theo từng module.** Mỗi bản phát hành gắn tag cho gốc và từng adapter: gin/v0.1.0, echo/v0.1.0, fiber/v0.1.0

## Xem trước bài giới thiệu

[<img src="images/deck-vi.png" alt="Xem trước bài giới thiệu">](hitechcloud-go-core-vi.pdf)
