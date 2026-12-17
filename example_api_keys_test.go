package paddle_test

import (
	"context"
	"fmt"
	"os"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
)

// Demonstrates how to list API keys.
func Example_api_keys_list() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{apiKeys}}})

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

	// Get a collection of API keys.
	res, err := client.ListAPIKeys(ctx, &paddle.ListAPIKeysRequest{})
	if err != nil {
		fmt.Println(err)
		return
	}

	// Iterate the API keys.
	err = res.Iter(ctx, func(v *paddle.APIKey) (bool, error) {
		fmt.Println(v.ID, v.Status, v.Rotatable)
		return true, nil
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	// Output:
	// apikey_01jkdpbhazdpn3wpcya45as9tg active true
	// apikey_01jkdpcy050kbc638ekh5ps5hj active false
}

// Demonstrates how to get an API key.
func Example_api_keys_get() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{apiKey}}})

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

	res, err := client.GetAPIKey(ctx, &paddle.GetAPIKeyRequest{
		APIKeyID: "apikey_01jkdpbhazdpn3wpcya45as9tg",
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(res.Name, res.Status, res.Permissions)
	// Output:
	// CRM integration active [address.read business.read customer.read subscription.read transaction.read]
}

// Demonstrates how to list the rotations of an API key.
func Example_api_keys_listRotations() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{apiKeyRotations}}})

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

	// Get a collection of rotations for an API key, newest first.
	res, err := client.ListAPIKeyRotations(ctx, &paddle.ListAPIKeyRotationsRequest{
		APIKeyID: "apikey_01jkdpbhazdpn3wpcya45as9tg",
		OrderBy:  paddle.PtrTo(paddle.OrderByIDDesc),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	// Iterate the rotations.
	err = res.Iter(ctx, func(v *paddle.APIKeyRotation) (bool, error) {
		fmt.Println(v.ID, v.Status)
		return true, nil
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	// Output:
	// apkrot_01kjnm4a3w4jqdbtqvb2jwjdf7 completed
}

// Demonstrates how to rotate an API key. The new key is only returned once, so store it securely.
func Example_api_keys_createRotation() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{apiKeyRotationCreated}}, statusCode: 201})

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

	res, err := client.CreateAPIKeyRotation(ctx, &paddle.CreateAPIKeyRotationRequest{
		APIKeyID:           "apikey_01jkdpbhazdpn3wpcya45as9tg",
		GracePeriodSeconds: paddle.PtrTo(3600),
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	// Never print or log res.NewKey: it's a secret. Store it somewhere safe instead.
	fmt.Println(res.ID, res.Status, res.NewKey != "")
	// Output:
	// apkrot_01kjnm4a3w4jqdbtqvb2jwjdf7 pending true
}

// Demonstrates how to get a rotation of an API key.
func Example_api_keys_getRotation() {
	// Create a mock HTTP server for this example - skip over this bit!
	s := mockServerForExample(mockServerResponse{stub: &stub{paths: []stubPath{apiKeyRotation}}})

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

	res, err := client.GetAPIKeyRotation(ctx, &paddle.GetAPIKeyRotationRequest{
		APIKeyID:   "apikey_01jkdpbhazdpn3wpcya45as9tg",
		RotationID: "apkrot_01kjnm4a3w4jqdbtqvb2jwjdf7",
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	// ExpiresAt is when the old secret stops working. It is null until the new secret is first used.
	expiresAt := "not activated"
	if res.ExpiresAt != nil {
		expiresAt = *res.ExpiresAt
	}

	fmt.Println(res.Status, res.GracePeriodSeconds, expiresAt)
	// Output:
	// completed 3600 2026-10-02T10:05:00.000Z
}
