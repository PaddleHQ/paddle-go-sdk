package paddle_test

import (
	"context"
	"fmt"
	"os"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
)

// Demonstrates how to get the API root, for example to check that an API key works.
func Example_api_root_get() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{apiRoot}}})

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

	res, err := client.GetAPIRoot(ctx, &paddle.GetAPIRootRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.API.Environment)

	// Account is null when the request doesn't have valid credentials.
	if res.Caller.Account == nil {
		fmt.Println("not authenticated")
		return
	}

	fmt.Println(res.Caller.Account.ID, len(res.Caller.Permissions))

	// Output:
	// production
	// slr_01k1e8w9df9pz73s399svdkxtg 4
}
