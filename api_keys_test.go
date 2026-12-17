package paddle_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"

	"github.com/stretchr/testify/require"
)

// Asserts the method, path and body each API keys operation sends.
func TestAPIKeysClient_Requests(t *testing.T) {
	tests := []struct {
		name       string
		call       func(ctx context.Context, c *paddle.SDK) error
		wantMethod string
		wantPath   string
		wantBody   string
	}{
		{
			name: "create api key rotation",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.CreateAPIKeyRotation(ctx, &paddle.CreateAPIKeyRotationRequest{
					APIKeyID:           "apikey_01jkdpbhazdpn3wpcya45as9tg",
					GracePeriodSeconds: paddle.PtrTo(3600),
					NewKeyExpiresAt:    paddle.PtrTo("2026-11-02T00:00:00Z"),
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/api-keys/apikey_01jkdpbhazdpn3wpcya45as9tg/rotations",
			wantBody:   `{"grace_period_seconds":3600,"new_key_expires_at":"2026-11-02T00:00:00Z"}`,
		},
		{
			name: "create api key rotation with zero grace period",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.CreateAPIKeyRotation(ctx, &paddle.CreateAPIKeyRotationRequest{
					APIKeyID:           "apikey_01jkdpbhazdpn3wpcya45as9tg",
					GracePeriodSeconds: paddle.PtrTo(0),
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/api-keys/apikey_01jkdpbhazdpn3wpcya45as9tg/rotations",
			wantBody:   `{"grace_period_seconds":0}`,
		},
		{
			name: "create api key rotation without grace period",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.CreateAPIKeyRotation(ctx, &paddle.CreateAPIKeyRotationRequest{
					APIKeyID: "apikey_01jkdpbhazdpn3wpcya45as9tg",
				})
				return err
			},
			wantMethod: http.MethodPost,
			wantPath:   "/api-keys/apikey_01jkdpbhazdpn3wpcya45as9tg/rotations",
			wantBody:   `{"grace_period_seconds":null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath, gotBody string
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				gotMethod, gotPath, gotBody = r.Method, r.URL.Path, string(b)

				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"data":{}}`))
			}))
			t.Cleanup(s.Close)

			c, err := paddle.New("pdl_test_key", paddle.WithBaseURL(s.URL))
			require.NoError(t, err)

			require.NoError(t, tt.call(t.Context(), c))
			require.Equal(t, tt.wantMethod, gotMethod)
			require.Equal(t, tt.wantPath, gotPath)
			if tt.wantBody == "" {
				require.Empty(t, gotBody)
			} else {
				require.JSONEq(t, tt.wantBody, gotBody)
			}
		})
	}
}

func TestAPIKeysClient_CreateAPIKeyRotation_cannotBeRotated(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"type":"request_error","code":"api_key_cannot_be_rotated","detail":"This API key doesn't support rotation."}}`))
	}))
	t.Cleanup(s.Close)

	c, err := paddle.New("pdl_test_key", paddle.WithBaseURL(s.URL))
	require.NoError(t, err)

	_, err = c.CreateAPIKeyRotation(t.Context(), &paddle.CreateAPIKeyRotationRequest{
		APIKeyID:           "apikey_01jkdpbhazdpn3wpcya45as9tg",
		GracePeriodSeconds: paddle.PtrTo(3600),
	})
	require.True(t, errors.Is(err, paddle.ErrAPIKeyCannotBeRotated))
}
