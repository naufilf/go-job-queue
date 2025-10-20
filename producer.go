// producer.go
package main

import (
	"context"
	"log"
)

func main() {
	ctx := context.Background()
	client := NewClient()

	task1, err := NewEmailTask("friend@example.com", "Hello from the job queue!")
	if err != nil {
		log.Fatalf("Could not create task: %v", err)
	}
	client.Enqueue(ctx, task1)
	log.Printf("Enqueued task ID: %s", task1.ID)

	task2, err := NewEmailTask("boss@example.com", "Here is the report you requested.")
	if err != nil {
		log.Fatalf("Could not create task: %v", err)
	}
	client.Enqueue(ctx, task2)
	log.Printf("Enqueued task ID: %s", task2.ID)
}