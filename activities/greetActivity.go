package activities

import (
	"context"
	"fmt"
)

// GreetActivity is an activity that generates a greeting message.
func GreetActivity(ctx context.Context, name string) (string, error) {
	greeting := fmt.Sprintf("Hello, %s!", name)
	return greeting, nil
}
