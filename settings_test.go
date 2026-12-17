package paddle_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"

	"github.com/stretchr/testify/require"
)

// Asserts the method, path and exact body that each Settings operation sends.
func TestSettingsRequests(t *testing.T) {
	tests := []struct {
		name       string
		call       func(ctx context.Context, c *paddle.SDK) error
		wantMethod string
		wantPath   string
		wantBody   string // empty means no body is sent
	}{
		{
			name: "update balance currency",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateBalanceCurrency(ctx, &paddle.UpdateBalanceCurrencyRequest{
					Preferred: paddle.NewPatchField(paddle.BalanceCurrencyCodeGBP),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/balance-currency",
			wantBody:   `{"preferred":"GBP"}`,
		},
		{
			name: "update checkout features, false is sent",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutFeatures(ctx, &paddle.UpdateCheckoutFeaturesRequest{
					DiscountsEnabled:           paddle.NewPatchField(false),
					AudienceOptIn:              paddle.NewPatchField(paddle.AudienceOptInChoice),
					SavedPaymentMethodsEnabled: paddle.NewPatchField(false),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-features",
			wantBody:   `{"discounts_enabled":false,"audience_opt_in":"choice","saved_payment_methods_enabled":false}`,
		},
		{
			name: "update checkout payment method settings",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutPaymentMethodSettings(ctx, &paddle.UpdateCheckoutPaymentMethodSettingsRequest{
					PaymentMethods: paddle.CheckoutPaymentMethodsUpdate{
						ApplePay: &paddle.CheckoutPaymentMethodSettingUpdate{Enabled: true},
						Alipay:   &paddle.CheckoutPaymentMethodSettingUpdate{Enabled: false},
					},
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-payment-methods",
			wantBody:   `{"payment_methods":{"apple_pay":{"enabled":true},"alipay":{"enabled":false}}}`,
		},
		{
			name: "update checkout payment method settings, zero value",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutPaymentMethodSettings(ctx, &paddle.UpdateCheckoutPaymentMethodSettingsRequest{})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-payment-methods",
			wantBody:   `{"payment_methods":{}}`,
		},
		{
			name: "update checkout recovery",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutRecovery(ctx, &paddle.UpdateCheckoutRecoveryRequest{
					Enabled: paddle.NewPatchField(true),
					Discount: paddle.NewPtrPatchField(paddle.CheckoutRecoveryDiscountUpdate{
						Type:   paddle.CheckoutRecoveryDiscountTypePercentage,
						Amount: "10",
					}),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-recovery",
			wantBody:   `{"enabled":true,"discount":{"type":"percentage","amount":"10"}}`,
		},
		{
			name: "update checkout recovery, clear discount and disable",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutRecovery(ctx, &paddle.UpdateCheckoutRecoveryRequest{
					Enabled:  paddle.NewPatchField(false),
					Discount: paddle.NewNullPatchField[*paddle.CheckoutRecoveryDiscountUpdate](),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-recovery",
			wantBody:   `{"enabled":false,"discount":null}`,
		},
		{
			name: "update checkout recovery, zero-value discount keeps required fields",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutRecovery(ctx, &paddle.UpdateCheckoutRecoveryRequest{
					Discount: paddle.NewPtrPatchField(paddle.CheckoutRecoveryDiscountUpdate{}),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-recovery",
			wantBody:   `{"discount":{"type":"","amount":""}}`,
		},
		{
			name: "update checkout styles overlay",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutStylesOverlay(ctx, &paddle.UpdateCheckoutStylesOverlayRequest{
					PrimaryCheckoutColor: paddle.NewPtrPatchField("#2E1065"),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-styles-overlay",
			wantBody:   `{"primary_checkout_color":"#2E1065"}`,
		},
		{
			name: "update checkout styles overlay, clear color",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutStylesOverlay(ctx, &paddle.UpdateCheckoutStylesOverlayRequest{
					PrimaryCheckoutColor: paddle.NewNullPatchField[*string](),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-styles-overlay",
			wantBody:   `{"primary_checkout_color":null}`,
		},
		{
			name: "update checkout url",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutURL(ctx, &paddle.UpdateCheckoutURLRequest{
					DefaultURL: "https://example.com/checkout",
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-url",
			wantBody:   `{"default_url":"https://example.com/checkout"}`,
		},
		{
			name: "update checkout url, zero value still sends required default_url",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutURL(ctx, &paddle.UpdateCheckoutURLRequest{})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/checkout-url",
			wantBody:   `{"default_url":""}`,
		},
		{
			name: "update currency conversions",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCurrencyConversions(ctx, &paddle.UpdateCurrencyConversionsRequest{
					Conversions: map[paddle.CurrencyCode]paddle.CurrencyConversionUpdate{
						paddle.CurrencyCodeGBP: {Enabled: true},
						paddle.CurrencyCodeUSD: {Enabled: false},
					},
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/currency-conversions",
			wantBody:   `{"GBP":{"enabled":true},"USD":{"enabled":false}}`,
		},
		{
			name: "update currency conversions, nil map",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCurrencyConversions(ctx, &paddle.UpdateCurrencyConversionsRequest{})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/currency-conversions",
		},
		{
			name: "update statement descriptor settings",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateStatementDescriptorSettings(ctx, &paddle.UpdateStatementDescriptorSettingsRequest{
					Name: paddle.NewPatchField("AEROEDIT"),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/statement-descriptor",
			wantBody:   `{"name":"AEROEDIT"}`,
		},
		{
			name: "update tax settings",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateTaxSettings(ctx, &paddle.UpdateTaxSettingsRequest{
					DefaultTaxMode: paddle.NewPatchField(paddle.DefaultTaxModeInclusive),
				})
				return err
			},
			wantMethod: http.MethodPatch,
			wantPath:   "/settings/tax",
			wantBody:   `{"default_tax_mode":"inclusive"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotMethod, gotPath string
			var gotBody []byte
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotBody, _ = io.ReadAll(r.Body)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"data":{},"meta":{"request_id":"e5b3cbd2-0d4c-4bd0-9b3f-2c5b0c5e0f1a"}}`))
			}))
			t.Cleanup(s.Close)

			c, err := paddle.New("pdl_test_key", paddle.WithBaseURL(s.URL))
			require.NoError(t, err)

			require.NoError(t, tt.call(t.Context(), c))
			require.Equal(t, tt.wantMethod, gotMethod)
			require.Equal(t, tt.wantPath, gotPath)

			if tt.wantBody == "" {
				require.Empty(t, gotBody)
				return
			}

			require.JSONEq(t, tt.wantBody, string(gotBody))
		})
	}
}

// A nil currency conversions map must encode as an empty object, never null.
func TestUpdateCurrencyConversionsRequestMarshalsEmptyObject(t *testing.T) {
	b, err := json.Marshal(paddle.UpdateCurrencyConversionsRequest{})
	require.NoError(t, err)
	require.Equal(t, `{}`, string(b))
}
