package main

import (
	"log"
	"context"
	"os"
	"my-org/greeting/workflows"
	"go.temporal.io/sdk/client"
)

func main() {
	// Create a Temporal client
	c, err := client.NewClient(client.Options{})
	if err != nil {
		log.Fatal("Failed to create Temporal client:", err)
	}
	defer c.Close()
	
	options := client.StartWorkflowOptions{
		ID:        "hello_workflow",
		TaskQueue: "hello-task-queue",
	}

	we, err := c.ExecuteWorkflow(context.Background(), options, workflows.HelloWorkflow, os.Args[1])
	if err != nil {
		log.Fatal("Failed to execute workflow:", err)
	}
	log.Println("Started workflow", "WorkflowID", we.GetID(), "RunID", we.GetRunID())

	var result string
	err = we.Get(context.Background(), &result)

	if err != nil {
		log.Fatal("Failed to get workflow result:", err)
	}
	log.Println("Workflow result:", result)
}