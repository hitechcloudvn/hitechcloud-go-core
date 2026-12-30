<p align="center"><img src="images/banner-en.png" alt="HiTechCloud Go Core"></p>

# HiTechCloud Go Core: showcase

**English** · [Tiếng Việt](SHOWCASE.vi.md) · [Back to README](../../README.md)

Shared configuration and webhook middleware for the HiTechCloud Go web modules.

Download: [PowerPoint](hitechcloud-go-core-en.pptx) · [PDF](hitechcloud-go-core-en.pdf)

## One base for every product module

| Before | With this project |
| --- | --- |
| Each integration reads environment variables in its own way | LoadConfig applies one order: environment, your source, default |
| Webhook checks differ between Gin, Echo and Fiber | One Verifier interface works in all four frameworks |
| A secret ends up in a log line | The printed configuration never contains secrets |

## What the library contains

<img src="images/features-en.png" alt="LoadConfig; Webhook middleware; Generic events; Client in context; Separate adapters; JSON error answers">

## How a signed request is handled

<img src="images/flow-en.png" alt="Read → Verify → Store the event → Call the handler">

## Four Go modules in one repository

| Part | What it does |
| --- | --- |
| hitechcloud-go-core | Root module for net/http: configuration, verifier, middleware, client context |
| gin | Adapter package hitechcloudgin |
| echo | Adapter package hitechcloudecho for Echo v5 |
| fiber | Adapter package hitechcloudfiber for Fiber v3 |
| examples/nethttp | A small server with a signed webhook route |

## Use it on its own

1. Add the root module, plus one adapter if you use a framework
2. Write a Verifier for your webhook
3. Wrap the handler with Webhook or WebhookHandler

```bash
# in your go.mod folder
MOD=github.com/hitechcloudvn/hitechcloud-go-core
go get $MOD@v0.1.0
go get $MOD/gin@v0.1.0      # or /echo, /fiber

# run the example from a clone of this repository
export EXAMPLE_WEBHOOK_SECRET=change-me
go run ./examples/nethttp
```

## Good to know

- **Usually not a direct dependency.** For Pay Connect, Registrar, Sender and Status Page use the ready go-web modules
- **Adapters need newer Go.** Gin, Echo v5 and Fiber v3 follow the Go version of their framework
- **Tags per module.** A release tags the root and each adapter: gin/v0.1.0, echo/v0.1.0, fiber/v0.1.0

## Deck preview

[<img src="images/deck-en.png" alt="Deck preview">](hitechcloud-go-core-en.pdf)
