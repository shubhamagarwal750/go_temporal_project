package workflows

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

// HelloWorkflow is a workflow that calls the GreetActivity to generate a greeting message.
func HelloWorkflow(ctx workflow.Context, name string) (string, error) {
	// Set activity options
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 10,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)
	var result string
	// Call the GreetActivity
	err := workflow.ExecuteActivity(ctx, "GreetActivity", name).Get(ctx, &result)
	if err != nil {
		return "", err
	}
	return result, nil
}
