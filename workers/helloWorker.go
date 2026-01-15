package main

import (
	"log"

	"my-org/greeting/activities"
	"my-org/greeting/workflows"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	// Create a Temporal client
	c, err := client.NewClient(client.Options{})
	if err != nil {
		log.Fatal("Failed to create Temporal client:", err)
	}
	defer c.Close()

	// Create a worker
	w := worker.New(c, "hello-task-queue", worker.Options{})

	// Register the workflow and activity
	w.RegisterWorkflow(workflows.HelloWorkflow)
	w.RegisterActivity(activities.GreetActivity)

	// Start the worker
	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatal("Failed to start worker:", err)
	}
}
