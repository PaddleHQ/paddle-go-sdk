package paddle_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testSignature = `ts=1710929255;h1=6c05ef8fa83c44d751be6d259ec955ce5638e2c54095bf128e408e2fce1589c8`
	testPayload   = `{"data":{"id":"pri_01hsdn96k2hxjzsq5yerecdj9j","name":null,"status":"active","quantity":{"maximum":999999,"minimum":1},"tax_mode":"account_setting","product_id":"pro_01hsdn8qp7yydry3x1yeg6a9rv","unit_price":{"amount":"1000","currency_code":"USD"},"custom_data":null,"description":"testing","import_meta":null,"trial_period":null,"billing_cycle":{"interval":"month","frequency":1},"unit_price_overrides":[]},"event_id":"evt_01hsdn97563968dy0szkmgjwh3","event_type":"price.created","occurred_at":"2024-03-20T10:07:35.590857Z","notification_id":"ntf_01hsdn977e920kbgzt6r6c9rqc"}`
	testSecretKey = `pdl_ntfset_01hsdn8d43dt7mezr1ef2jtbaw_hKkRiCGyyRhbFwIUuqiTBgI7gnWoV0Gr`
)

func TestVerifier_Verify(t *testing.T) {
	type args struct {
		name string

		payload   string
		signature string
		secretKey string
		opts      []paddle.VerifierOption

		expectedResult bool
		expectedError  error
	}

	now := time.Now()

	cases := []args{
		{
			name: "valid signature",

			payload:   testPayload,
			signature: signWebhookForExample(testSecretKey, testPayload, now),
			secretKey: testSecretKey,

			expectedResult: true,
		},
		{
			name: "missing signature",

			payload:   testPayload,
			secretKey: testSecretKey,

			expectedResult: false,
			expectedError:  paddle.ErrMissingSignature,
		},
		{
			name: "invalid payload",

			payload:   `{}`,
			signature: signWebhookForExample(testSecretKey, testPayload, now),
			secretKey: testSecretKey,

			expectedResult: false,
		},
		{
			name: "invalid signature format",

			payload:   testPayload,
			signature: `ts=x;h1=y`,
			secretKey: testSecretKey,

			expectedResult: false,
			expectedError:  paddle.ErrInvalidSignatureFormat,
		},
		{
			name: "invalid secret key",

			payload:   testPayload,
			signature: signWebhookForExample(testSecretKey, testPayload, now),
			secretKey: `abc`,

			expectedResult: false,
		},
		{
			name: "timestamp too old",

			payload:   testPayload,
			signature: testSignature,
			secretKey: testSecretKey,

			expectedResult: false,
			expectedError:  paddle.ErrReplayAttack,
		},
		{
			name: "timestamp in the future",

			payload:   testPayload,
			signature: signWebhookForExample(testSecretKey, testPayload, now.Add(time.Minute)),
			secretKey: testSecretKey,

			expectedResult: false,
			expectedError:  paddle.ErrReplayAttack,
		},
		{
			name: "timestamp within custom tolerance",

			payload:   testPayload,
			signature: signWebhookForExample(testSecretKey, testPayload, now.Add(-time.Minute)),
			secretKey: testSecretKey,
			opts:      []paddle.VerifierOption{paddle.VerifierWithTimestampTolerance(2 * time.Minute)},

			expectedResult: true,
		},
		{
			name: "timestamp check disabled",

			payload:   testPayload,
			signature: testSignature,
			secretKey: testSecretKey,
			opts:      []paddle.VerifierOption{paddle.VerifierWithoutTimestampVerification()},

			expectedResult: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.payload))
			req.Header.Set("Paddle-Signature", c.signature)

			ok, err := paddle.NewWebhookVerifier(c.secretKey, c.opts...).Verify(req)

			assert.Equal(t, c.expectedResult, ok)

			if c.expectedError == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, c.expectedError)
			}

			// Assert that the body was restored for future reads
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)

			assert.Equal(t, c.payload, string(body))
		})
	}
}

func TestVerifier_Middleware(t *testing.T) {
	type args struct {
		name string

		payload   string
		signature string
		secretKey string

		expectedStatus int
		expectedBody   string
	}

	cases := []args{
		{
			name: "valid signature",

			payload:   testPayload,
			signature: signWebhookForExample(testSecretKey, testPayload, time.Now()),
			secretKey: testSecretKey,

			expectedStatus: http.StatusOK,
		},
		{
			name: "missing signature",

			payload:   testPayload,
			secretKey: testSecretKey,

			expectedStatus: http.StatusBadRequest,
			expectedBody:   "missing signature\n",
		},
		{
			name: "invalid payload",

			payload:   `{}`,
			signature: signWebhookForExample(testSecretKey, testPayload, time.Now()),
			secretKey: testSecretKey,

			expectedStatus: http.StatusForbidden,
			expectedBody:   "signature mismatch\n",
		},
		{
			name: "timestamp too old",

			payload:   testPayload,
			signature: testSignature,
			secretKey: testSecretKey,

			expectedStatus: http.StatusBadRequest,
			expectedBody:   "timestamp is too old or too far in the future\n",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.payload))
			req.Header.Set("Paddle-Signature", c.signature)

			rr := httptest.NewRecorder()

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			paddle.NewWebhookVerifier(c.secretKey).Middleware(next).ServeHTTP(rr, req)

			assert.Equal(t, c.expectedStatus, rr.Code)
			assert.Equal(t, c.expectedBody, rr.Body.String())
		})
	}
}

func TestVerifier_VerifySignature(t *testing.T) {
	now := time.Now()
	valid := signWebhookForExample(testSecretKey, testPayload, now)

	cases := []struct {
		name string

		body      string
		signature string
		opts      []paddle.VerifierOption

		expectedResult bool
		expectedError  error
	}{
		{
			name:           "valid signature",
			body:           testPayload,
			signature:      valid,
			expectedResult: true,
		},
		{
			name:           "valid signature with surrounding whitespace",
			body:           testPayload,
			signature:      "  " + valid + "\n",
			expectedResult: true,
		},
		{
			name:      "tampered body",
			body:      strings.Replace(testPayload, `"amount":"1000"`, `"amount":"1"`, 1),
			signature: valid,
		},
		{
			name:      "signed with another secret",
			body:      testPayload,
			signature: signWebhookForExample("another-secret", testPayload, now),
		},
		{
			name:          "missing header",
			body:          testPayload,
			expectedError: paddle.ErrMissingSignature,
		},
		{
			name:          "malformed header",
			body:          testPayload,
			signature:     `ts=x;h1=y`,
			expectedError: paddle.ErrInvalidSignatureFormat,
		},
		{
			name:          "header without timestamp",
			body:          testPayload,
			signature:     valid[strings.Index(valid, ";")+1:],
			expectedError: paddle.ErrInvalidSignatureFormat,
		},
		{
			name:          "timestamp too old",
			body:          testPayload,
			signature:     testSignature,
			expectedError: paddle.ErrReplayAttack,
		},
		{
			name:          "timestamp in the future",
			body:          testPayload,
			signature:     signWebhookForExample(testSecretKey, testPayload, now.Add(time.Minute)),
			expectedError: paddle.ErrReplayAttack,
		},
		{
			name:           "timestamp within custom tolerance",
			body:           testPayload,
			signature:      signWebhookForExample(testSecretKey, testPayload, now.Add(-time.Minute)),
			opts:           []paddle.VerifierOption{paddle.VerifierWithTimestampTolerance(2 * time.Minute)},
			expectedResult: true,
		},
		{
			name:          "timestamp outside custom tolerance",
			body:          testPayload,
			signature:     signWebhookForExample(testSecretKey, testPayload, now.Add(-time.Minute)),
			opts:          []paddle.VerifierOption{paddle.VerifierWithTimestampTolerance(30 * time.Second)},
			expectedError: paddle.ErrReplayAttack,
		},
		{
			name:           "timestamp check disabled",
			body:           testPayload,
			signature:      testSignature,
			opts:           []paddle.VerifierOption{paddle.VerifierWithoutTimestampVerification()},
			expectedResult: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ok, err := paddle.NewWebhookVerifier(testSecretKey, c.opts...).VerifySignature(c.signature, []byte(c.body))

			assert.Equal(t, c.expectedResult, ok)

			if c.expectedError == nil {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, c.expectedError)
			}
		})
	}
}

// A request with a bad header is rejected before its body is read, as it was before VerifySignature existed.
func TestVerifier_Verify_RejectsHeaderBeforeReadingBody(t *testing.T) {
	body := &countingReader{r: strings.NewReader(testPayload)}
	req := httptest.NewRequest(http.MethodPost, "/", body)
	req.Header.Set("Paddle-Signature", testSignature)

	ok, err := paddle.NewWebhookVerifier(testSecretKey).Verify(req)

	assert.False(t, ok)
	require.ErrorIs(t, err, paddle.ErrReplayAttack)
	assert.Zero(t, body.n)
}

type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n

	return n, err
}
