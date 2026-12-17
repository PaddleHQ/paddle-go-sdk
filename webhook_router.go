package paddle

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"sync"

	"github.com/PaddleHQ/paddle-go-sdk/v6/pkg/paddlenotification"
)

var (
	// ErrWebhookSignatureInvalid is returned by WebhookRouter.Dispatch when the signature is missing,
	// malformed, outside the timestamp tolerance or doesn't match the body.
	ErrWebhookSignatureInvalid = errors.New("invalid webhook signature")

	// ErrWebhookDecode is returned by WebhookRouter.Dispatch when a verified body can't be decoded.
	ErrWebhookDecode = errors.New("cannot decode webhook body")

	// ErrWebhookVerifierRequired is returned by NewWebhookRouter when verifier is nil.
	ErrWebhookVerifierRequired = errors.New("webhook router requires a WebhookVerifier")
)

// WebhookHandlerError wraps an error returned by a webhook handler.
type WebhookHandlerError struct {
	// EventID: Unique Paddle ID for the event, prefixed with `evt_`.
	EventID string
	// EventType: Type of the event, such as `subscription.created`.
	EventType paddlenotification.EventTypeName
	// Err is the error the handler returned.
	Err error
}

// Error implements the error interface.
func (e *WebhookHandlerError) Error() string {
	return fmt.Sprintf("webhook handler for %s event %s: %v", e.EventType, e.EventID, e.Err)
}

// Unwrap returns the error the handler returned.
func (e *WebhookHandlerError) Unwrap() error {
	return e.Err
}

type webhookHandlerFunc func(ctx context.Context, event paddlenotification.NotificationEvent) error

// WebhookRouter verifies webhooks, decodes them with paddlenotification.Unmarshal and calls the
// handler registered for the event's type. Register handlers with HandleWebhook.
//
// It's an http.Handler, so it can be mounted in any router. Use Dispatch when you have the body
// outside an HTTP server, such as in a serverless function or a queue consumer.
//
// Handlers can be registered while the router is serving.
type WebhookRouter struct {
	verifier *WebhookVerifier

	mu       sync.RWMutex
	handlers map[reflect.Type]webhookHandlerFunc
	fallback webhookHandlerFunc
}

var _ http.Handler = (*WebhookRouter)(nil)

// WebhookRouterOption defines a functional option for configuring the router.
type WebhookRouterOption func(*WebhookRouter)

// WebhookRouterWithFallback sets a handler for events that have no handler registered, including
// event types this SDK version doesn't know, which arrive as *paddlenotification.GenericNotificationEvent.
// Without a fallback, those events are acknowledged and dropped.
func WebhookRouterWithFallback(fn func(ctx context.Context, event paddlenotification.NotificationEvent) error) WebhookRouterOption {
	return func(r *WebhookRouter) {
		r.fallback = fn
	}
}

// NewWebhookRouter creates a WebhookRouter that verifies every webhook with verifier.
// It returns ErrWebhookVerifierRequired if verifier is nil.
func NewWebhookRouter(verifier *WebhookVerifier, opts ...WebhookRouterOption) (*WebhookRouter, error) {
	if verifier == nil {
		return nil, ErrWebhookVerifierRequired
	}

	r := &WebhookRouter{verifier: verifier, handlers: map[reflect.Type]webhookHandlerFunc{}}
	for _, opt := range opts {
		opt(r)
	}

	return r, nil
}

// HandleWebhook registers fn for events of type *E, such as *paddlenotification.SubscriptionCreated,
// the pointer types paddlenotification.Unmarshal returns. Types that aren't events, such as
// *paddlenotification.SubscriptionNotification, don't compile.
//
// Like http.ServeMux, it panics on setup mistakes: if fn is nil, or if a handler for *E is already registered.
func HandleWebhook[E any, PE interface {
	*E
	paddlenotification.Event
}](r *WebhookRouter, fn func(ctx context.Context, event PE) error) {
	t := reflect.TypeFor[PE]()

	if fn == nil {
		panic(fmt.Sprintf("paddle: nil handler for %s", t))
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.handlers[t]; exists {
		panic(fmt.Sprintf("paddle: a webhook handler for %s is already registered", t))
	}

	r.handlers[t] = func(ctx context.Context, event paddlenotification.NotificationEvent) error {
		// Dispatch only calls this handler for events of type *E.
		e, _ := event.(PE)

		return fn(ctx, e)
	}
}

// Dispatch verifies body against the Paddle-Signature header value, decodes it and calls the handler
// registered for its event type. Events with no handler and no fallback return nil.
//
// It returns an error wrapping ErrWebhookSignatureInvalid or ErrWebhookDecode, or a
// *WebhookHandlerError when the handler fails. The body must be the exact bytes Paddle sent.
func (r *WebhookRouter) Dispatch(ctx context.Context, signatureHeader string, body []byte) error {
	ok, err := r.verifier.VerifySignature(signatureHeader, body)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWebhookSignatureInvalid, err)
	}

	if !ok {
		return ErrWebhookSignatureInvalid
	}

	event, err := paddlenotification.Unmarshal(body)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrWebhookDecode, err)
	}

	handler := r.handlerFor(event)
	if handler == nil {
		return nil
	}

	if err := handler(ctx, event); err != nil {
		return newWebhookHandlerError(event, err)
	}

	return nil
}

// ServeHTTP reads the request body, up to 2 MB, and dispatches it. It responds with:
//   - 200 when the event was handled, or has no handler.
//   - 400 when the body can't be read or decoded.
//   - 401 when the signature is invalid.
//   - 413 when the body is over 2 MB.
//   - 500 when the handler returns an error. The error isn't written to the response.
//
// Paddle retries failed deliveries.
func (r *WebhookRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, req.Body, maxWebhookBodySize))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "webhook body too large", http.StatusRequestEntityTooLarge)

			return
		}

		http.Error(w, "cannot read webhook body", http.StatusBadRequest)

		return
	}

	err = r.Dispatch(req.Context(), req.Header.Get(paddleSignatureHeader), body)

	var handlerErr *WebhookHandlerError

	switch {
	case err == nil:
		w.WriteHeader(http.StatusOK)
	case errors.As(err, &handlerErr):
		http.Error(w, "webhook handler failed", http.StatusInternalServerError)
	case errors.Is(err, ErrWebhookSignatureInvalid):
		http.Error(w, ErrWebhookSignatureInvalid.Error(), http.StatusUnauthorized)
	case errors.Is(err, ErrWebhookDecode):
		http.Error(w, ErrWebhookDecode.Error(), http.StatusBadRequest)
	default:
		http.Error(w, "webhook dispatch failed", http.StatusInternalServerError)
	}
}

func (r *WebhookRouter) handlerFor(event paddlenotification.NotificationEvent) webhookHandlerFunc {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if handler, ok := r.handlers[reflect.TypeOf(event)]; ok {
		return handler
	}

	return r.fallback
}

func newWebhookHandlerError(event paddlenotification.NotificationEvent, err error) *WebhookHandlerError {
	handlerErr := &WebhookHandlerError{Err: err}
	if e, ok := event.(paddlenotification.Event); ok {
		handlerErr.EventID, handlerErr.EventType = e.ID(), e.Type()
	}

	return handlerErr
}
