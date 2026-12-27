# Changelog

All notable changes to this project are documented here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/).

## [0.1.0] - 2026-12-27

### Added
- `LoadConfig`: base URL, API key/secret, webhook secret, timeout, retries and environment (`production` or `ote`) from `<PREFIX>_*` environment variables and an optional `Source` (configuration file); User API and OTE default base URLs.
- `Verifier[E]` interface, `VerifierFunc[E]`, sentinel errors `ErrInvalidSignature`, `ErrNotConfigured`, `ErrBody`, `Reject`/`WriteRejection` JSON answers.
- net/http middleware `Webhook`, `WebhookHandler`, `EventFrom`, body limit and custom error handler options.
- Client injection: `WithClient`, `ClientFrom`, `MustClientFrom`, `ClientMiddleware`.
- Sub-modules `gin` (Gin), `echo` (Echo v5) and `fiber` (Fiber v3) with `Webhook`, `Event`, `Client`, `ClientFrom`.
