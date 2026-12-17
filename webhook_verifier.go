package paddle

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrMissingSignature is returned when the signature is missing.
	ErrMissingSignature = errors.New("missing signature")

	// ErrInvalidSignatureFormat is returned when the signature format is invalid.
	ErrInvalidSignatureFormat = errors.New("invalid signature format")

	// ErrReplayAttack is returned when the webhook timestamp is too far in the past or future.
	ErrReplayAttack = errors.New("timestamp is too old or too far in the future")
)

// signatureRegexp matches the Paddle-Signature header format, e.g.:
//
//	ts=1671552777;h1=eb4d0dc8853be92b7f063b9f3ba5233eb920a09459b6e6b2c26705b4364db151
//
// More information can be found here: https://developer.paddle.com/webhooks/signature-verification.
var signatureRegexp = regexp.MustCompile(`^ts=(\d+);h1=([a-f0-9]{64})$`)

// paddleSignatureHeader is the header Paddle sends the webhook signature in.
const paddleSignatureHeader = "Paddle-Signature"

// maxWebhookBodySize caps how much of a webhook body is read.
const maxWebhookBodySize = 2 << 20 // 2 MB

// DefaultTimestampTolerance is how far the webhook timestamp may be from the current time before
// the webhook is rejected as a replay.
const DefaultTimestampTolerance = 5 * time.Second

// WebhookVerifier is used to verify webhook requests from Paddle.
type WebhookVerifier struct {
	secretKey          []byte
	timestampTolerance *time.Duration
}

// VerifierOption defines a functional option for configuring the verifier.
type VerifierOption func(*WebhookVerifier)

// NewWebhookVerifier creates a new WebhookVerifier with the given secret key and optional config.
func NewWebhookVerifier(secretKey string, opts ...VerifierOption) *WebhookVerifier {
	tolerance := DefaultTimestampTolerance

	wv := &WebhookVerifier{secretKey: []byte(secretKey), timestampTolerance: &tolerance}
	for _, opt := range opts {
		opt(wv)
	}
	return wv
}

// VerifierWithTimestampTolerance sets how far the webhook timestamp may be from the current time,
// in either direction. Defaults to DefaultTimestampTolerance.
func VerifierWithTimestampTolerance(d time.Duration) VerifierOption {
	return func(wv *WebhookVerifier) {
		wv.timestampTolerance = &d
	}
}

// VerifierWithoutTimestampVerification disables timestamp verification, removing replay protection.
// Not recommended outside of testing.
func VerifierWithoutTimestampVerification() VerifierOption {
	return func(wv *WebhookVerifier) {
		wv.timestampTolerance = nil
	}
}

// Verify verifies the signature and timestamp of a webhook request.
func (wv *WebhookVerifier) Verify(req *http.Request) (bool, error) {
	sig, err := wv.parseSignature(req.Header.Get(paddleSignatureHeader))
	if err != nil {
		return false, err
	}

	req.Body = http.MaxBytesReader(nil, req.Body, maxWebhookBodySize)

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return false, err
	}

	req.Body = io.NopCloser(bytes.NewBuffer(body))

	return wv.matches(sig, body), nil
}

// VerifySignature verifies a webhook body against its Paddle-Signature header value, checking the
// signature and timestamp as Verify does. Use it when you have the raw body rather than an
// *http.Request, such as in a serverless function or a queue consumer.
// The body must be the exact bytes Paddle sent: decoding and re-encoding the JSON breaks the signature.
func (wv *WebhookVerifier) VerifySignature(signatureHeader string, body []byte) (bool, error) {
	sig, err := wv.parseSignature(signatureHeader)
	if err != nil {
		return false, err
	}

	return wv.matches(sig, body), nil
}

type parsedSignature struct {
	ts  string
	mac []byte
}

// parseSignature validates the header and the timestamp before the body is read, so a request with a
// bad header is rejected without consuming its body.
func (wv *WebhookVerifier) parseSignature(header string) (parsedSignature, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return parsedSignature{}, ErrMissingSignature
	}

	matches := signatureRegexp.FindStringSubmatch(header)
	if len(matches) != 3 {
		return parsedSignature{}, ErrInvalidSignatureFormat
	}

	tsStr := matches[1]

	if wv.timestampTolerance != nil {
		tsInt, err := strconv.ParseInt(tsStr, 10, 64)
		if err != nil {
			return parsedSignature{}, ErrInvalidSignatureFormat
		}

		now := time.Now().Unix()
		if math.Abs(float64(now-tsInt)) > wv.timestampTolerance.Seconds() {
			return parsedSignature{}, ErrReplayAttack
		}
	}

	mac, err := hex.DecodeString(matches[2])
	if err != nil {
		return parsedSignature{}, err
	}

	return parsedSignature{ts: tsStr, mac: mac}, nil
}

func (wv *WebhookVerifier) matches(sig parsedSignature, body []byte) bool {
	// Construct HMAC using ts:body format as per Paddle docs
	mac := hmac.New(sha256.New, wv.secretKey)
	mac.Write([]byte(sig.ts))
	mac.Write([]byte(":"))
	mac.Write(body)

	return hmac.Equal(sig.mac, mac.Sum(nil))
}

// Middleware returns a middleware that verifies the signature of a webhook request.
func (wv *WebhookVerifier) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok, err := wv.Verify(r)
		if err != nil && (errors.Is(err, ErrMissingSignature) || errors.Is(err, ErrInvalidSignatureFormat) || errors.Is(err, ErrReplayAttack)) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		} else if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if !ok {
			http.Error(w, "signature mismatch", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
