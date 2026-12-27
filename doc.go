// Package hitechcloud is the shared foundation of the HiTechCloud Go framework integrations
// (github.com/hitechcloudvn/hitechcloud-<product>-go-web).
//
// It provides configuration from the environment ([LoadConfig]), the [Verifier] interface implemented by each
// product integration with its SDK's VerifyWebhook, net/http middleware that verifies webhooks over the raw body
// and answers 401 JSON on failure ([Webhook]), and helpers to share a client through the request context
// ([WithClient], [ClientFrom], [ClientMiddleware]). Adapters for Gin, Echo and Fiber live in the gin, echo and
// fiber sub-modules so that net/http users do not download those frameworks.
package hitechcloud
