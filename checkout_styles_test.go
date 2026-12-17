package paddle_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"

	"github.com/stretchr/testify/require"
)

// Asserts the method, path and exact body that each Checkout styles operation sends.
func TestCheckoutStylesRequests(t *testing.T) {
	tests := []struct {
		name     string
		call     func(ctx context.Context, c *paddle.SDK) error
		wantVerb string
		wantBody string // empty means no body is sent
	}{
		{
			name: "update, one deep color leaves siblings out",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutStyle(ctx, &paddle.UpdateCheckoutStyleRequest{
					Modes: paddle.NewPatchField(paddle.CheckoutStyleModesUpdate{
						Dark: &paddle.CheckoutStyleDarkConfigUpdate{
							Buttons: &paddle.CheckoutStyleDarkButtonsUpdate{
								Primary: &paddle.CheckoutStyleDarkPrimaryButtonUpdate{
									BackgroundColor: paddle.PtrTo("#06C668"),
								},
							},
						},
					}),
				})
				return err
			},
			wantVerb: http.MethodPatch,
			wantBody: `{"modes":{"dark":{"buttons":{"primary":{"background_color":"#06C668"}}}}}`,
		},
		{
			name: "update, false booleans are sent",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutStyle(ctx, &paddle.UpdateCheckoutStyleRequest{
					Shared: paddle.NewPatchField(paddle.CheckoutStyleSharedUpdate{
						Buttons: &paddle.CheckoutStyleSharedButtonsUpdate{FocusEnabled: paddle.PtrTo(false)},
						Globals: &paddle.CheckoutStyleSharedGlobalsUpdate{UseContainerPadding: paddle.PtrTo(false)},
						Inputs:  &paddle.CheckoutStyleSharedInputsUpdate{BoxShadow: paddle.PtrTo(false)},
						Labels:  &paddle.CheckoutStyleSharedLabelsUpdate{Visible: paddle.PtrTo(false)},
					}),
				})
				return err
			},
			wantVerb: http.MethodPatch,
			wantBody: `{"shared":{"buttons":{"focus_enabled":false},"globals":{"use_container_padding":false},` +
				`"inputs":{"box_shadow":false},"labels":{"visible":false}}}`,
		},
		{
			name: "update, enums and sizes",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutStyle(ctx, &paddle.UpdateCheckoutStyleRequest{
					Shared: paddle.NewPatchField(paddle.CheckoutStyleSharedUpdate{
						Buttons: &paddle.CheckoutStyleSharedButtonsUpdate{
							Primary: &paddle.CheckoutStyleSharedPrimaryButtonUpdate{BorderWidth: paddle.PtrTo("0")},
						},
						Globals: &paddle.CheckoutStyleSharedGlobalsUpdate{
							FontFamily: paddle.PtrTo(paddle.CheckoutStyleFontFamilyGeorgia),
							MaxWidth:   paddle.PtrTo("800px"),
						},
						Labels: &paddle.CheckoutStyleSharedLabelsUpdate{
							FontWeight: paddle.PtrTo(paddle.CheckoutStyleFontWeightBold),
							Position:   paddle.PtrTo(paddle.CheckoutStyleLabelPositionTopLeft),
						},
					}),
				})
				return err
			},
			wantVerb: http.MethodPatch,
			wantBody: `{"shared":{"buttons":{"primary":{"border_width":"0"}},` +
				`"globals":{"font_family":"Georgia, serif","max_width":"800px"},` +
				`"labels":{"font_weight":"bold","position":"top-left"}}}`,
		},
		{
			name: "update, spec request example",
			call: func(ctx context.Context, c *paddle.SDK) error {
				_, err := c.UpdateCheckoutStyle(ctx, specUpdateCheckoutStyleExample())
				return err
			},
			wantVerb: http.MethodPatch,
			wantBody: `{"modes":{"dark":{"buttons":{"payment_method":{"border_color":"#3A3A46"},"primary":{"background_color":"#06C668","background_color_hover":"#05B25E","border_color":"#06C668","border_color_hover":"#05B25E","color":"#FFFFFF","color_hover":"#FFFFFF"},"secondary":{"background_color":"#1F1F27","background_color_hover":"#1F1F27","border_color":"#06C668","border_color_hover":"#05B25E","color":"#06C668","color_hover":"#05B25E"}},"globals":{"focus_border_color_active":"#258d84","focus_box_shadow_color_active":"#36cec2"},"inputs":{"background_color":"#1F1F27","border_color":"#3A3A46","checkbox":{"background_color":"#1F1F27"},"color":"#FFFFFF","text":{"placeholder_color":"#9393A8"}},"labels":{"color":"#FFFFFF"},"links":{"color":"#06C668","color_hover":"#06C668"},"notifications":{"container":{"background_color":"#1F1F27","border_color":"#3A3A46"}}}}}`,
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
			require.Equal(t, tt.wantVerb, gotMethod)
			require.Equal(t, "/checkout-styles", gotPath)

			if tt.wantBody == "" {
				require.Empty(t, gotBody)
				return
			}

			require.JSONEq(t, tt.wantBody, string(gotBody))
		})
	}
}

// Decoding then re-encoding the spec examples must be lossless, so every property has a field.
func TestCheckoutStyleRoundTrip(t *testing.T) {
	for _, f := range []string{"testdata/checkout_style.json", "testdata/checkout_style_updated.json"} {
		t.Run(f, func(t *testing.T) {
			raw, err := exampleData.ReadFile(f)
			require.NoError(t, err)

			var env struct {
				Data json.RawMessage `json:"data"`
			}
			require.NoError(t, json.Unmarshal(raw, &env))

			var cs paddle.CheckoutStyle
			dec := json.NewDecoder(strings.NewReader(string(env.Data)))
			dec.DisallowUnknownFields()
			require.NoError(t, dec.Decode(&cs))

			out, err := json.Marshal(cs)
			require.NoError(t, err)
			require.JSONEq(t, string(env.Data), string(out))
		})
	}
}

// The update types must mirror the response types field for field, as the spec requires.
func TestCheckoutStyleUpdateMirrorsResponse(t *testing.T) {
	pairs := map[reflect.Type]reflect.Type{
		reflect.TypeFor[paddle.CheckoutStyleShared](): reflect.TypeFor[paddle.CheckoutStyleSharedUpdate](),
		reflect.TypeFor[paddle.CheckoutStyleModes]():  reflect.TypeFor[paddle.CheckoutStyleModesUpdate](),
	}
	for resp, upd := range pairs {
		assertMirrors(t, resp, upd)
	}
}

func assertMirrors(t *testing.T, resp, upd reflect.Type) {
	t.Helper()
	require.Equal(t, resp.NumField(), upd.NumField(), "%s vs %s", resp, upd)
	for i := range resp.NumField() {
		rf, uf := resp.Field(i), upd.Field(i)
		require.Equal(t, rf.Tag.Get("json"), uf.Tag.Get("json"), "%s.%s", upd, uf.Name)
		require.Equal(t, reflect.Pointer, uf.Type.Kind(), "%s.%s must be a pointer", upd, uf.Name)
		if rf.Type.Kind() == reflect.Struct {
			assertMirrors(t, rf.Type, uf.Type.Elem())
			continue
		}
		require.Equal(t, rf.Type, uf.Type.Elem(), "%s.%s", upd, uf.Name)
	}
}

// specUpdateCheckoutStyleExample builds the request example from the spec's update-checkout-style operation.
func specUpdateCheckoutStyleExample() *paddle.UpdateCheckoutStyleRequest {
	return &paddle.UpdateCheckoutStyleRequest{
		Modes: paddle.NewPatchField(paddle.CheckoutStyleModesUpdate{
			Dark: &paddle.CheckoutStyleDarkConfigUpdate{
				Buttons: &paddle.CheckoutStyleDarkButtonsUpdate{
					PaymentMethod: &paddle.CheckoutStyleDarkPaymentMethodButtonUpdate{BorderColor: paddle.PtrTo("#3A3A46")},
					Primary: &paddle.CheckoutStyleDarkPrimaryButtonUpdate{
						BackgroundColor:      paddle.PtrTo("#06C668"),
						BackgroundColorHover: paddle.PtrTo("#05B25E"),
						BorderColor:          paddle.PtrTo("#06C668"),
						BorderColorHover:     paddle.PtrTo("#05B25E"),
						Color:                paddle.PtrTo("#FFFFFF"),
						ColorHover:           paddle.PtrTo("#FFFFFF"),
					},
					Secondary: &paddle.CheckoutStyleDarkSecondaryButtonUpdate{
						BackgroundColor:      paddle.PtrTo("#1F1F27"),
						BackgroundColorHover: paddle.PtrTo("#1F1F27"),
						BorderColor:          paddle.PtrTo("#06C668"),
						BorderColorHover:     paddle.PtrTo("#05B25E"),
						Color:                paddle.PtrTo("#06C668"),
						ColorHover:           paddle.PtrTo("#05B25E"),
					},
				},
				Globals: &paddle.CheckoutStyleDarkGlobalsUpdate{
					FocusBorderColorActive:    paddle.PtrTo("#258d84"),
					FocusBoxShadowColorActive: paddle.PtrTo("#36cec2"),
				},
				Inputs: &paddle.CheckoutStyleDarkInputsUpdate{
					BackgroundColor: paddle.PtrTo("#1F1F27"),
					BorderColor:     paddle.PtrTo("#3A3A46"),
					Checkbox:        &paddle.CheckoutStyleDarkCheckboxInputUpdate{BackgroundColor: paddle.PtrTo("#1F1F27")},
					Color:           paddle.PtrTo("#FFFFFF"),
					Text:            &paddle.CheckoutStyleDarkTextInputUpdate{PlaceholderColor: paddle.PtrTo("#9393A8")},
				},
				Labels: &paddle.CheckoutStyleDarkLabelsUpdate{Color: paddle.PtrTo("#FFFFFF")},
				Links: &paddle.CheckoutStyleDarkLinksUpdate{
					Color:      paddle.PtrTo("#06C668"),
					ColorHover: paddle.PtrTo("#06C668"),
				},
				Notifications: &paddle.CheckoutStyleDarkNotificationsUpdate{
					Container: &paddle.CheckoutStyleDarkNotificationContainerUpdate{
						BackgroundColor: paddle.PtrTo("#1F1F27"),
						BorderColor:     paddle.PtrTo("#3A3A46"),
					},
				},
			},
		}),
	}
}
