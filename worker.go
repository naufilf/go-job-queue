package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"
	"github.com/redis/go-redis/v9"
)

type Worker struct {
	redis *redis.Client
}

func NewWorker() *Worker {
	redisdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	return &Worker{redis: redisdb}
}

func (worker *Worker) Start(ctx context.Context) {
	log.Println("WORKER starting...")
	for {
		result, err := worker.redis.BRPop(ctx, 0, QueueName).Result()
		if err != nil {
			log.Printf("Error fetching task from queue: %v", err)
			continue
		}

		var task Task
		err = json.Unmarshal([]byte(result[1]), &task) // returns error if unmarshalling (?) fails
		if err != nil {
			log.Printf("Error unmarshaling the task: %v", err)
			continue
		}

		log.Printf("Processing task ID: %s, Type: %s", task.ID, task.Type)
		worker.processTask(&task)
	}
}

func (worker *Worker) processTask(task *Task) {
	switch task.Type{
	case "email:send":
		var payload map[string]string
		json.Unmarshal(task.Payload, &payload)
		fmt.Printf("--> Sending email to %s: '%s' \n", payload["recipient"], payload["body"])
		time.Sleep(2 * time.Second)
	default:
		log.Printf("Unknown task type: %s", task.Type)
	}

	log.Printf("Finished task ID: %s", task.ID)
}

// test