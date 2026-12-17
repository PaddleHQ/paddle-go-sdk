package paddle_test

import (
	"context"
	"fmt"
	"os"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
)

// Demonstrates how to get balance currency settings.
func Example_settings_get_balance_currency() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{balanceCurrency}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetBalanceCurrency(ctx, &paddle.GetBalanceCurrencyRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Primary, res.Preferred, res.Enabled)
	// Output:
	// USD GBP [USD]
}

// Demonstrates how to update balance currency settings.
func Example_settings_update_balance_currency() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{balanceCurrency}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.UpdateBalanceCurrency(ctx, &paddle.UpdateBalanceCurrencyRequest{
		Preferred: paddle.NewPatchField(paddle.BalanceCurrencyCodeGBP),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Primary, res.Preferred)
	// Output:
	// USD GBP
}

// Demonstrates how to get checkout feature settings.
func Example_settings_get_checkout_features() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutFeatures}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetCheckoutFeatures(ctx, &paddle.GetCheckoutFeaturesRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.DiscountsEnabled, res.AudienceOptIn, res.SavedPaymentMethodsEnabled)
	// Output:
	// true choice true
}

// Demonstrates how to update checkout feature settings.
func Example_settings_update_checkout_features() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutFeatures}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.UpdateCheckoutFeatures(ctx, &paddle.UpdateCheckoutFeaturesRequest{
		DiscountsEnabled: paddle.NewPatchField(true),
		AudienceOptIn:    paddle.NewPatchField(paddle.AudienceOptInChoice),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.DiscountsEnabled, res.AudienceOptIn)
	// Output:
	// true choice
}

// Demonstrates how to get checkout payment method settings.
func Example_settings_get_checkout_payment_method_settings() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutPaymentMethodSettings}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetCheckoutPaymentMethodSettings(ctx, &paddle.GetCheckoutPaymentMethodSettingsRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.PaymentMethods.ApplePay.Enabled, res.PaymentMethods.Blik.Available)
	// Output:
	// true false
}

// Demonstrates how to update checkout payment method settings.
func Example_settings_update_checkout_payment_method_settings() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutPaymentMethodSettings}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.UpdateCheckoutPaymentMethodSettings(ctx, &paddle.UpdateCheckoutPaymentMethodSettingsRequest{
		PaymentMethods: paddle.CheckoutPaymentMethodsUpdate{
			ApplePay: &paddle.CheckoutPaymentMethodSettingUpdate{Enabled: true},
			Alipay:   &paddle.CheckoutPaymentMethodSettingUpdate{Enabled: false},
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.PaymentMethods.ApplePay.Enabled, res.PaymentMethods.Alipay.Enabled)
	// Output:
	// true false
}

// Demonstrates how to get checkout recovery settings.
func Example_settings_get_checkout_recovery() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutRecovery}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetCheckoutRecovery(ctx, &paddle.GetCheckoutRecoveryRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Enabled)
	if res.Discount != nil {
		fmt.Println(res.Discount.Type, res.Discount.Amount)
	}
	// Output:
	// true
	// percentage 10
}

// Demonstrates how to update checkout recovery settings.
func Example_settings_update_checkout_recovery() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutRecovery}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	// Use paddle.NewNullPatchField[*paddle.CheckoutRecoveryDiscountUpdate]() to stop offering a discount.
	res, err := client.UpdateCheckoutRecovery(ctx, &paddle.UpdateCheckoutRecoveryRequest{
		Enabled: paddle.NewPatchField(true),
		Discount: paddle.NewPtrPatchField(paddle.CheckoutRecoveryDiscountUpdate{
			Type:   paddle.CheckoutRecoveryDiscountTypePercentage,
			Amount: "10",
		}),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Enabled)
	if res.Discount != nil {
		fmt.Println(res.Discount.Amount)
	}
	// Output:
	// true
	// 10
}

// Demonstrates how to get overlay checkout style settings.
func Example_settings_get_checkout_styles_overlay() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutStylesOverlay}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetCheckoutStylesOverlay(ctx, &paddle.GetCheckoutStylesOverlayRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	if res.PrimaryCheckoutColor != nil {
		fmt.Println(*res.PrimaryCheckoutColor)
	}
	// Output:
	// #2E1065
}

// Demonstrates how to update overlay checkout style settings.
func Example_settings_update_checkout_styles_overlay() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutStylesOverlay}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	// Use paddle.NewNullPatchField[*string]() to clear the brand color.
	res, err := client.UpdateCheckoutStylesOverlay(ctx, &paddle.UpdateCheckoutStylesOverlayRequest{
		PrimaryCheckoutColor: paddle.NewPtrPatchField("#2E1065"),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	if res.PrimaryCheckoutColor != nil {
		fmt.Println(*res.PrimaryCheckoutColor)
	}
	// Output:
	// #2E1065
}

// Demonstrates how to get checkout URL settings.
func Example_settings_get_checkout_url() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutURL}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetCheckoutURL(ctx, &paddle.GetCheckoutURLRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	// DefaultURL is nil until a default checkout URL is set.
	if res.DefaultURL != nil {
		fmt.Println(*res.DefaultURL)
	}
	// Output:
	// https://example.com/checkout
}

// Demonstrates how to update checkout URL settings.
func Example_settings_update_checkout_url() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutURL}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	// DefaultURL is required. Once set, it can be changed but not cleared.
	res, err := client.UpdateCheckoutURL(ctx, &paddle.UpdateCheckoutURLRequest{
		DefaultURL: "https://example.com/checkout",
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	if res.DefaultURL != nil {
		fmt.Println(*res.DefaultURL)
	}
	// Output:
	// https://example.com/checkout
}

// Demonstrates how to get currency conversion settings.
func Example_settings_get_currency_conversions() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{currencyConversions}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetCurrencyConversions(ctx, &paddle.GetCurrencyConversionsRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(len(res.Conversions), res.Conversions[paddle.CurrencyCodeEUR].Enabled, res.Conversions[paddle.CurrencyCodeBRL].Enabled)
	// Output:
	// 33 true false
}

// Demonstrates how to update currency conversion settings.
func Example_settings_update_currency_conversions() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{currencyConversions}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.UpdateCurrencyConversions(ctx, &paddle.UpdateCurrencyConversionsRequest{
		Conversions: map[paddle.CurrencyCode]paddle.CurrencyConversionUpdate{
			paddle.CurrencyCodeGBP: {Enabled: true},
		},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Conversions[paddle.CurrencyCodeGBP].Enabled)
	// Output:
	// true
}

// Demonstrates how to get statement descriptor settings.
func Example_settings_get_statement_descriptor_settings() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{statementDescriptorSettings}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetStatementDescriptorSettings(ctx, &paddle.GetStatementDescriptorSettingsRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Name)
	fmt.Println(res.Preview.Default)
	// Output:
	// AEROEDIT
	// PADDLE.NET* AEROEDIT
}

// Demonstrates how to update statement descriptor settings.
func Example_settings_update_statement_descriptor_settings() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{statementDescriptorSettings}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.UpdateStatementDescriptorSettings(ctx, &paddle.UpdateStatementDescriptorSettingsRequest{
		Name: paddle.NewPatchField("AEROEDIT"),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Name)
	// Output:
	// AEROEDIT
}

// Demonstrates how to get tax settings.
func Example_settings_get_tax_settings() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{taxSettings}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.GetTaxSettings(ctx, &paddle.GetTaxSettingsRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.DefaultTaxMode)
	// Output:
	// inclusive
}

// Demonstrates how to update tax settings.
func Example_settings_update_tax_settings() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{taxSettings}}})

	// Create a new Paddle client.
	client, err := paddle.New(
		os.Getenv("PADDLE_API_KEY"),
		paddle.WithBaseURL(s.URL), // Uses the mock server, you will not need this in your integration.
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.Background()

	res, err := client.UpdateTaxSettings(ctx, &paddle.UpdateTaxSettingsRequest{
		DefaultTaxMode: paddle.NewPatchField(paddle.DefaultTaxModeInclusive),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.DefaultTaxMode)
	// Output:
	// inclusive
}
