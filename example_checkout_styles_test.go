package paddle_test

import (
	"context"
	"fmt"
	"os"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
)

// Demonstrates how to get the inline checkout style settings.
func Example_checkout_styles_get() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutStyle}}})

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

	res, err := client.GetCheckoutStyle(ctx, &paddle.GetCheckoutStyleRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Shared.Globals.FontFamily == paddle.CheckoutStyleFontFamilyLato, res.Shared.Buttons.Primary.Height)
	fmt.Println(res.Modes.Light.Buttons.Primary.BackgroundColor, res.Modes.Dark.Inputs.BackgroundColor)
	// Output:
	// true 44px
	// #06C668 #333333
}

// Demonstrates how to change some inline checkout style settings. Fields you leave out keep their current value.
func Example_checkout_styles_update() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{checkoutStyleUpdated}}})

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

	res, err := client.UpdateCheckoutStyle(ctx, &paddle.UpdateCheckoutStyleRequest{
		Modes: paddle.NewPatchField(paddle.CheckoutStyleModesUpdate{
			Dark: &paddle.CheckoutStyleDarkConfigUpdate{
				Inputs: &paddle.CheckoutStyleDarkInputsUpdate{
					BackgroundColor: paddle.PtrTo("#1F1F27"),
					BorderColor:     paddle.PtrTo("#3A3A46"),
				},
			},
		}),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Modes.Dark.Inputs.BackgroundColor, res.Modes.Dark.Inputs.BorderColor)
	// Output:
	// #1F1F27 #3A3A46
}
