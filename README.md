# Paddle GO SDK

[Paddle Billing](https://developer.paddle.com/?utm_source=dx&utm_medium=paddle-go-sdk) is the developer-first merchant of record, designed for modern SaaS, AI, mobile app, and digital product businesses. We take care of payments, tax, subscriptions, and metrics with one unified API that does it all.

This is a [Go](https://go.dev/) SDK that you can use to integrate Paddle Billing with applications written in server-side Go.

For working with Paddle in your frontend, use [Paddle.js](https://developer.paddle.com/paddlejs/overview?utm_source=dx&utm_medium=paddle-go-sdk). You can open checkouts, securely collect payment information, build pricing pages, and integrate with Paddle Retain.  

> **Important:** This package works with Paddle Billing. It does not support Paddle Classic. To work with Paddle Classic, see: [Paddle Classic dev docs](https://classic.paddle.com/?utm_source=dx&utm_medium=paddle-go-sdk)

## Learn more

- [Paddle API reference](https://developer.paddle.com/api-reference/overview?utm_source=dx&utm_medium=paddle-go-sdk)
- [Sign up for Paddle Billing](https://login.paddle.com/signup?utm_source=dx&utm_medium=paddle-go-sdk)

## Requirements

Go 1.26 or later

## Before you begin

If you've used this SDK, we'd love to hear how you found it! Email us at [team-dx@paddle.com](mailto:team-dx@paddle.com) with any thoughts.

## Installation

Make sure your project is using Go Modules (it will have a go.mod file in its root if it already is):

```bash
go mod init
```

To install the Paddle Go SDK, use the following command:

```bash
go get github.com/PaddleHQ/paddle-go-sdk/v6
```

Then, reference paddle-go-sdk in a Go program with import:

```go
import (
    paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
)
```

## Usage

To authenticate, you'll need an API key. You can create and manage API keys in **Paddle > Developer tools > Authentication**.

Pass your API key while initializing a new Paddle client.

``` go
import (
    paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
)

client, err := paddle.New(
    os.Getenv("PADDLE_API_KEY"),
    paddle.WithBaseURL(paddle.ProductionBaseURL),
)
```

You can now use the client to make requests to the Paddle API.

## Examples

Below are some concise examples to get you going. You can also compile and run the [testable examples](#testable-examples).

### List all entities

You can list supported entities with the `List*` function. It returns an iterator to help when working with multiple pages.
``` go
products, err := client.ListProducts(ctx, &paddle.ListProductsRequest{IncludePrices: true})
if err != nil {
    panic(err)
}

err = products.Iter(ctx, func(p *paddle.Product) (bool, error) {
    // Do something with the product
    fmt.Printf("%+v\n", p)
    return true, nil
})
if err != nil {
    panic(err)
}
```

### Create an entity

You can create a supported entity with the `Create*` function. It accepts the resource's corresponding `Create*Request` operation e.g. `CreateProductRequest`. The created entity is returned.

``` go
product, err := client.CreateProduct(ctx, &paddle.CreateProductRequest{
    Name:        "Test Product - GO SDK",
    TaxCategory: paddle.TaxCategoryStandard,
})
if err != nil {
    panic(err)
}
fmt.Printf("%+v\n", product)
```

### Update an entity

You can update a supported entity with the `Update*` function. It accepts the `ID` of the entity to update and the corresponding `Update*Request` operation e.g. `UpdateProductRequest`. The updated entity is returned.

``` go
product, err := client.UpdateProduct(ctx, &paddle.UpdateProductRequest{
    ProductID: product.ID,
    Name:      paddle.NewPatchField("Test Product - GO SDK Updated"),
})
if err != nil {
    panic(err)
}
fmt.Printf("%+v\n", product)
```

### Get an entity

You can get an entity with the `Get*` function. It accepts the `ID` of the entity to get and the corresponding `Get*Request` operation e.g. `GetProductRequest`. The entity is returned.

``` go
product, err := client.GetProduct(ctx, &paddle.GetProductRequest{
    ProductID: productID, 
    IncludePrices: true
})
if err != nil {
    panic(err)
}
fmt.Printf("%+v\n", product)
```

## Resources

### Webhook signature verification

The SDK includes a couple of helper functions to verify webhook signatures sent by Notifications from Paddle.

You could use a middleware to verify the signature of the incoming request before processing it.

```go
verifier := paddle.NewWebhookVerifier(os.Getenv("WEBHOOK_SECRET_KEY"))
// Wrap your handler with the verifier.Middleware method
handler := verifier.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    // The request making it this far means the webhook was verified
    // Best practice here is to check if you have processed this webhook already using the event id
    // At this point you should store for async processing
    // For example a local queue or db entry

    // Respond as soon as possible with a 200 OK
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"success": true}`))
}))
```

Alternatively you can verify the signature of the incoming request manually.

``` go
webhookVerifier := paddle.NewWebhookVerifier(os.Getenv("WEBHOOK_SECRET_KEY"))
// Note: the request (req *http.Request) should be pass exactly as it comes without altering it.
ok, err := webhookVerifier.Verify(req)
```

If you already have the raw body, such as in a serverless function or a queue consumer, pass it with the `Paddle-Signature` header value to `VerifySignature`. The body must be the exact bytes Paddle sent.

```go
ok, err := webhookVerifier.VerifySignature(signatureHeader, body)
```

Once verified, `paddlenotification.Unmarshal(body)` returns the typed event, such as `*paddlenotification.SubscriptionCreated`. Event types this SDK version doesn't know return a `*paddlenotification.GenericNotificationEvent`. `Unmarshal` doesn't verify the signature, so verify the request first.

```go
notification, err := paddlenotification.Unmarshal(body)
if err != nil {
    return err
}

switch n := notification.(type) {
case *paddlenotification.SubscriptionCreated:
    fmt.Println(n.Data.ID)
case *paddlenotification.GenericNotificationEvent:
    fmt.Println(n.EventType)
}
```

Webhooks with a timestamp more than 5 seconds from the current time are rejected with `paddle.ErrReplayAttack`. Use `paddle.VerifierWithTimestampTolerance` to change the tolerance.

### Webhook router

`paddle.WebhookRouter` verifies each webhook, decodes it with `paddlenotification.Unmarshal` and calls the handler registered for its event type. Register handlers with `paddle.HandleWebhook`. Each handler gets the typed event, so new event types work as soon as the SDK knows them.

```go
router, err := paddle.NewWebhookRouter(paddle.NewWebhookVerifier(os.Getenv("WEBHOOK_SECRET_KEY")))
if err != nil {
    panic(err)
}

paddle.HandleWebhook(router, func(ctx context.Context, event *paddlenotification.SubscriptionCreated) error {
    // Check you haven't processed event.EventID already, then handle or queue the event
    return nil
})
paddle.HandleWebhook(router, func(ctx context.Context, event *paddlenotification.TransactionCompleted) error {
    return nil
})
```

- Registering the same event type twice, or a nil handler, panics at startup, as `http.ServeMux` does. Handlers can be registered while the router is serving.
- Events with no handler are acknowledged and dropped. To receive them, including event types this SDK version doesn't know (as `*paddlenotification.GenericNotificationEvent`), pass `paddle.WebhookRouterWithFallback`.
- `ServeHTTP` reads up to 2 MB and responds with 200 when the event is handled or has no handler, 401 for an invalid signature, 400 for a body it can't decode, 413 for a body that's too large, and 500 when the handler returns an error. Paddle retries failed deliveries.

#### Mounting in an existing server

The router is an `http.Handler`, so mount it at the path you set for your notification destination.

```go
mux := http.NewServeMux()
mux.Handle("POST /webhooks/paddle", router)
```

Other routers take an `http.Handler` too:

- chi: `r.Method(http.MethodPost, "/webhooks/paddle", router)`
- Gin: `r.POST("/webhooks/paddle", gin.WrapH(router))`
- Echo: `e.POST("/webhooks/paddle", echo.WrapHandler(router))`
- Fiber: `app.Post("/webhooks/paddle", adaptor.HTTPHandler(router))`, with `github.com/gofiber/fiber/v2/middleware/adaptor`

Mount the router before any middleware that reads or rewrites the body, such as body decoding or gzip handling. The signature covers the exact bytes Paddle sent.

#### Serverless functions and queues

When you have the body outside an HTTP server, call `Dispatch` with the `Paddle-Signature` header value and the raw body. It returns an error wrapping `paddle.ErrWebhookSignatureInvalid` or `paddle.ErrWebhookDecode`, or a `*paddle.WebhookHandlerError` when your handler fails.

For example, in an AWS Lambda function behind API Gateway or a function URL:

```go
func handle(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
    body := []byte(req.Body)
    if req.IsBase64Encoded {
        decoded, err := base64.StdEncoding.DecodeString(req.Body)
        if err != nil {
            return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusBadRequest}, nil
        }
        body = decoded
    }

    // HTTP APIs and function URLs lowercase header names
    err := router.Dispatch(ctx, req.Headers["paddle-signature"], body)
    switch {
    case errors.Is(err, paddle.ErrWebhookSignatureInvalid):
        return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusUnauthorized}, nil
    case errors.Is(err, paddle.ErrWebhookDecode):
        return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusBadRequest}, nil
    case err != nil:
        return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusInternalServerError}, nil
    }

    return events.APIGatewayV2HTTPResponse{StatusCode: http.StatusOK}, nil
}
```

If you queue webhooks to process later, store the header value and the raw body together, and call `Dispatch` from the consumer. Set the verifier's timestamp tolerance to cover how long events wait in the queue, or verify with `WebhookVerifier.VerifySignature` before you queue and call `paddlenotification.Unmarshal` in the consumer.

#### A minimal server

```go
package main

import (
    "context"
    "log"
    "net/http"
    "os"

    paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
    "github.com/PaddleHQ/paddle-go-sdk/v6/pkg/paddlenotification"
)

func main() {
    router, err := paddle.NewWebhookRouter(paddle.NewWebhookVerifier(os.Getenv("WEBHOOK_SECRET_KEY")))
    if err != nil {
        log.Fatal(err)
    }

    paddle.HandleWebhook(router, func(ctx context.Context, event *paddlenotification.SubscriptionCreated) error {
        log.Printf("subscription %s created", event.Data.ID)
        return nil
    })

    mux := http.NewServeMux()
    mux.Handle("POST /webhooks/paddle", router)

    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

### Testable examples

The SDK uses [testable examples](https://go.dev/blog/examples) in Go, which are compiled and executed as part of testing the package.

These testable examples use a mock server that returns predefined responses. This approach means you can make sure the examples compile and execute as expected.

- [Create](./example_create_test.go)
- [Get](./example_get_test.go)
- [Update](./example_update_test.go)
- [List](./example_list_test.go)
- [List Events](./example_list_events_test.go)
- [Simulations](./example_simulations_test.go)
- [Webhook Unmarshalling](./example_webhook_unmarshal_test.go)
- [Webhook Verification](./example_webhook_verifier_test.go)
- [Webhook Router](./example_webhook_router_test.go)
- [429 Error Retry Handling](./example_retry_after_test.go)

These are not intended to be comprehensive for each and every operation. Instead, they cover the general flow of operations for entities as well as some useful examples. 

## Learn more

- [Paddle API reference](https://developer.paddle.com/api-reference/overview?utm_source=dx&utm_medium=paddle-go-sdk)
- [Sign up for Paddle Billing](https://login.paddle.com/signup?utm_source=dx&utm_medium=paddle-go-sdk)
