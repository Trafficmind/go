package trafficmind_test

import (
	"errors"
	"fmt"

	trafficmind "github.com/trafficmind/go"
	"github.com/trafficmind/go/types"
)

func ExampleNew() {
	client, err := trafficmind.New("test-key", "user@example.com")
	if err != nil {
		panic(err)
	}
	fmt.Println(client != nil)
	// Output: true
}

func Example_errorHandling() {
	err := fmt.Errorf("request failed: %w", &types.APIError{StatusCode: 429})
	if types.IsAPIError(err) {
		apiErr, _ := types.AsAPIError(err)
		fmt.Println(apiErr.StatusCode)
	}

	var viaAs *types.APIError
	if errors.As(err, &viaAs) {
		fmt.Println(viaAs.StatusCode)
	}
	// Output:
	// 429
	// 429
}
