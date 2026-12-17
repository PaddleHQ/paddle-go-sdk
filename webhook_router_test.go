package paddle_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/PaddleHQ/paddle-go-sdk/v6/pkg/paddlenotification"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const unknownEventPayload = `{"event_id":"evt_01hv9771tccgcm4y810d8zbceh","event_type":"something.new","occurred_at":"2024-03-20T10:07:35Z","data":{"id":"x"}}`

var errHandlerFailed = errors.New("handler failed")

func newTestRouter(t *testing.T, opts ...paddle.WebhookRouterOption) *paddle.WebhookRouter {
	t.Helper()

	r, err := paddle.NewWebhookRouter(paddle.NewWebhookVerifier(testSecretKey), opts...)
	require.NoError(t, err)

	return r
}

func sign(payload string) string {
	return signWebhookForExample(testSecretKey, payload, time.Now())
}

func TestWebhookRouter_Dispatch(t *testing.T) {
	t.Run("calls the typed handler", func(t *testing.T) {
		r := newTestRouter(t)

		var got *paddlenotification.PriceCreated

		paddle.HandleWebhook(r, func(_ context.Context, e *paddlenotification.PriceCreated) error {
			got = e
			return nil
		})
		paddle.HandleWebhook(r, func(_ context.Context, _ *paddlenotification.PriceUpdated) error {
			t.Error("price.updated handler called for price.created")
			return nil
		})

		require.NoError(t, r.Dispatch(context.Background(), sign(testPayload), []byte(testPayload)))
		require.NotNil(t, got)
		assert.Equal(t, "pri_01hsdn96k2hxjzsq5yerecdj9j", got.Data.ID)
		assert.Equal(t, "evt_01hsdn97563968dy0szkmgjwh3", got.EventID)
	})

	t.Run("passes the context through", func(t *testing.T) {
		type key struct{}

		r := newTestRouter(t)
		ctx := context.WithValue(context.Background(), key{}, "v")

		var got any

		paddle.HandleWebhook(r, func(ctx context.Context, _ *paddlenotification.PriceCreated) error {
			got = ctx.Value(key{})
			return nil
		})

		require.NoError(t, r.Dispatch(ctx, sign(testPayload), []byte(testPayload)))
		assert.Equal(t, "v", got)
	})

	t.Run("unregistered type returns nil", func(t *testing.T) {
		r := newTestRouter(t)

		assert.NoError(t, r.Dispatch(context.Background(), sign(testPayload), []byte(testPayload)))
		assert.NoError(t, r.Dispatch(context.Background(), sign(unknownEventPayload), []byte(unknownEventPayload)))
	})

	t.Run("fallback gets unregistered and unknown types", func(t *testing.T) {
		var got []paddlenotification.NotificationEvent

		r := newTestRouter(t, paddle.WebhookRouterWithFallback(func(_ context.Context, e paddlenotification.NotificationEvent) error {
			got = append(got, e)
			return nil
		}))

		require.NoError(t, r.Dispatch(context.Background(), sign(testPayload), []byte(testPayload)))
		require.NoError(t, r.Dispatch(context.Background(), sign(unknownEventPayload), []byte(unknownEventPayload)))

		require.Len(t, got, 2)
		assert.IsType(t, &paddlenotification.PriceCreated{}, got[0])
		require.IsType(t, &paddlenotification.GenericNotificationEvent{}, got[1])
		assert.Equal(t, paddlenotification.EventTypeName("something.new"), got[1].(*paddlenotification.GenericNotificationEvent).EventType)
	})

	t.Run("registered handler wins over the fallback", func(t *testing.T) {
		r := newTestRouter(t, paddle.WebhookRouterWithFallback(func(context.Context, paddlenotification.NotificationEvent) error {
			t.Error("fallback called for a registered type")
			return nil
		}))

		called := false

		paddle.HandleWebhook(r, func(context.Context, *paddlenotification.PriceCreated) error {
			called = true
			return nil
		})

		require.NoError(t, r.Dispatch(context.Background(), sign(testPayload), []byte(testPayload)))
		assert.True(t, called)
	})

	t.Run("handler error is wrapped", func(t *testing.T) {
		r := newTestRouter(t)
		paddle.HandleWebhook(r, func(context.Context, *paddlenotification.PriceCreated) error {
			return errHandlerFailed
		})

		err := r.Dispatch(context.Background(), sign(testPayload), []byte(testPayload))
		require.ErrorIs(t, err, errHandlerFailed)

		var handlerErr *paddle.WebhookHandlerError
		require.ErrorAs(t, err, &handlerErr)
		assert.Equal(t, "evt_01hsdn97563968dy0szkmgjwh3", handlerErr.EventID)
		assert.Equal(t, paddlenotification.EventTypeNamePriceCreated, handlerErr.EventType)
	})

	t.Run("invalid signature", func(t *testing.T) {
		r := newTestRouter(t, paddle.WebhookRouterWithFallback(func(context.Context, paddlenotification.NotificationEvent) error {
			t.Error("handler called for an unverified webhook")
			return nil
		}))

		cases := map[string]struct {
			signature string
			body      string
			wrapped   error
		}{
			"missing":       {body: testPayload, wrapped: paddle.ErrMissingSignature},
			"malformed":     {signature: "ts=x;h1=y", body: testPayload, wrapped: paddle.ErrInvalidSignatureFormat},
			"replayed":      {signature: testSignature, body: testPayload, wrapped: paddle.ErrReplayAttack},
			"tampered body": {signature: sign(testPayload), body: strings.Replace(testPayload, "1000", "1", 1)},
		}

		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				err := r.Dispatch(context.Background(), c.signature, []byte(c.body))
				require.ErrorIs(t, err, paddle.ErrWebhookSignatureInvalid)

				if c.wrapped != nil {
					assert.ErrorIs(t, err, c.wrapped)
				}
			})
		}
	})

	t.Run("decode error", func(t *testing.T) {
		r := newTestRouter(t)
		body := `{"event_type":"price.created","data":"not an object"}`

		err := r.Dispatch(context.Background(), sign(body), []byte(body))
		require.ErrorIs(t, err, paddle.ErrWebhookDecode)
	})
}

func TestWebhookRouter_ServeHTTP(t *testing.T) {
	r := newTestRouter(t)
	paddle.HandleWebhook(r, func(context.Context, *paddlenotification.PriceCreated) error {
		return nil
	})
	paddle.HandleWebhook(r, func(context.Context, *paddlenotification.PriceUpdated) error {
		return errHandlerFailed
	})

	updated := strings.Replace(testPayload, "price.created", "price.updated", 1)
	badJSON := `{"event_type":`

	cases := []struct {
		name      string
		body      string
		signature string

		expectedStatus int
		expectedBody   string
	}{
		{name: "handled", body: testPayload, signature: sign(testPayload), expectedStatus: http.StatusOK},
		{name: "unregistered type", body: unknownEventPayload, signature: sign(unknownEventPayload), expectedStatus: http.StatusOK},
		{name: "missing signature", body: testPayload, expectedStatus: http.StatusUnauthorized, expectedBody: "invalid webhook signature\n"},
		{name: "signature mismatch", body: updated, signature: sign(testPayload), expectedStatus: http.StatusUnauthorized},
		{name: "bad JSON", body: badJSON, signature: sign(badJSON), expectedStatus: http.StatusBadRequest},
		{
			name: "handler error", body: updated, signature: sign(updated),
			expectedStatus: http.StatusInternalServerError, expectedBody: "webhook handler failed\n",
		},
		{name: "body too large", body: strings.Repeat("a", 2<<20+1), expectedStatus: http.StatusRequestEntityTooLarge},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/webhooks", strings.NewReader(c.body))
			req.Header.Set("Paddle-Signature", c.signature)

			rr := httptest.NewRecorder()
			r.ServeHTTP(rr, req)

			assert.Equal(t, c.expectedStatus, rr.Code)

			if c.expectedBody != "" {
				assert.Equal(t, c.expectedBody, rr.Body.String())
			}
		})
	}

	t.Run("mounted in a ServeMux", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.Handle("POST /webhooks/paddle", r)

		req := httptest.NewRequest(http.MethodPost, "/webhooks/paddle", strings.NewReader(testPayload))
		req.Header.Set("Paddle-Signature", sign(testPayload))

		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})
}

func TestHandleWebhook_Panics(t *testing.T) {
	t.Run("duplicate registration", func(t *testing.T) {
		r := newTestRouter(t)
		fn := func(context.Context, *paddlenotification.PriceCreated) error { return nil }

		paddle.HandleWebhook(r, fn)
		assert.Panics(t, func() { paddle.HandleWebhook(r, fn) })
	})

	t.Run("nil handler", func(t *testing.T) {
		assert.Panics(t, func() {
			paddle.HandleWebhook[paddlenotification.PriceCreated](newTestRouter(t), nil)
		})
	})
}

func TestNewWebhookRouter_RequiresVerifier(t *testing.T) {
	r, err := paddle.NewWebhookRouter(nil)

	assert.Nil(t, r)
	require.ErrorIs(t, err, paddle.ErrWebhookVerifierRequired)
}

// Run with -race: registering handlers while dispatching must be safe.
func TestWebhookRouter_ConcurrentRegistration(t *testing.T) {
	r := newTestRouter(t)
	sig := sign(testPayload)

	var wg sync.WaitGroup

	register := []func(){
		func() {
			paddle.HandleWebhook(r, func(context.Context, *paddlenotification.PriceCreated) error { return nil })
		},
		func() {
			paddle.HandleWebhook(r, func(context.Context, *paddlenotification.PriceUpdated) error { return nil })
		},
		func() {
			paddle.HandleWebhook(r, func(context.Context, *paddlenotification.ProductCreated) error { return nil })
		},
	}

	for _, fn := range register {
		wg.Go(fn)
	}

	for range 20 {
		wg.Go(func() {
			assert.NoError(t, r.Dispatch(context.Background(), sig, []byte(testPayload)))
		})
	}

	wg.Wait()
}
