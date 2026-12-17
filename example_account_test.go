package paddle_test

import (
	"context"
	"fmt"
	"os"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
)

// Demonstrates how to get the account you're authenticated as.
func Example_account_get() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{account}}})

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

	res, err := client.GetAccount(ctx, &paddle.GetAccountRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.ID)

	// Email is nullable, so check it before use.
	if res.Email != nil {
		fmt.Println(*res.Email)
	}

	// Output:
	// slr_01k1e8w9df9pz73s399svdkxtg
	// billing@example.com
}

// Demonstrates how to update the contact email address of your account.
func Example_account_update() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{account}}})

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

	res, err := client.UpdateAccount(ctx, &paddle.UpdateAccountRequest{
		Email: paddle.NewPatchField("billing@example.com"),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	if res.Email != nil {
		fmt.Println(*res.Email)
	}

	// Output:
	// billing@example.com
}
