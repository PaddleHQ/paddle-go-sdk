package paddle_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/PaddleHQ/paddle-go-sdk/v6/pkg/paddlenotification"
)

// Demonstrates how to route verified webhooks to a handler for each event type.
func ExampleWebhookRouter() {
	// Create a WebhookVerifier with your secret key
	// You should keep your secret outside the src, e.g. as an env variable
	router, err := paddle.NewWebhookRouter(paddle.NewWebhookVerifier(exampleWebhookSecretKey))
	if err != nil {
		fmt.Println(err)
		return
	}

	// Register a handler for each event type you care about
	// Events with no handler are acknowledged with a 200 OK
	paddle.HandleWebhook(router, func(ctx context.Context, event *paddlenotification.PriceCreated) error {
		// Best practice here is to check if you have processed this webhook already using the event id
		fmt.Println("price created:", event.Data.ID)
		return nil
	})
	paddle.HandleWebhook(router, func(ctx context.Context, event *paddlenotification.SubscriptionCanceled) error {
		fmt.Println("subscription canceled:", event.Data.ID)
		return nil
	})

	// Mount the router in your server, like any http.Handler
	mux := http.NewServeMux()
	mux.Handle("POST /webhooks/paddle", router)

	// We're simulating a call to the server, everything below can be skipped in your implementation

	req := httptest.NewRequest(http.MethodPost, "/webhooks/paddle", strings.NewReader(exampleWebhookPayload))
	req.Header.Set("Paddle-Signature", signWebhookForExample(exampleWebhookSecretKey, exampleWebhookPayload, time.Now()))

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	fmt.Println(rr.Code)
	// Output:
	// price created: pri_01hsdn96k2hxjzsq5yerecdj9j
	// 200
}

// Demonstrates how to dispatch a webhook body you already have, such as in a serverless function or a queue consumer.
func ExampleWebhookRouter_Dispatch() {
	router, err := paddle.NewWebhookRouter(paddle.NewWebhookVerifier(exampleWebhookSecretKey))
	if err != nil {
		fmt.Println(err)
		return
	}

	paddle.HandleWebhook(router, func(ctx context.Context, event *paddlenotification.PriceCreated) error {
		fmt.Println("price created:", event.Data.ID)
		return nil
	})

	// The raw body and the Paddle-Signature header value, exactly as Paddle sent them
	body := []byte(exampleWebhookPayload)
	signature := signWebhookForExample(exampleWebhookSecretKey, exampleWebhookPayload, time.Now())

	err = router.Dispatch(context.Background(), signature, body)

	var handlerErr *paddle.WebhookHandlerError

	switch {
	case err == nil:
		fmt.Println("done")
	case errors.Is(err, paddle.ErrWebhookSignatureInvalid):
		// Reject the webhook: it didn't come from Paddle, or it's a replay
		fmt.Println("rejected:", err)
	case errors.Is(err, paddle.ErrWebhookDecode):
		fmt.Println("bad payload:", err)
	case errors.As(err, &handlerErr):
		// Fail so Paddle, or your queue, retries the event
		fmt.Println("retry", handlerErr.EventID, handlerErr.Err)
	}
	// Output:
	// price created: pri_01hsdn96k2hxjzsq5yerecdj9j
	// done
}
