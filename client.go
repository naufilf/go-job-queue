package main

import (
	"context"
	"encoding/json"
	"github.com/redis/go-redis/v9"
)

const (
	QueueName = "default_queue"
)

type Client struct {
	redis *redis.Client
}

func NewClient() *Client {
	redisdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	return &Client{redis: redisdb}
}

func (client *Client) Enqueue(ctx context.Context, task *Task) error {
		taskBytes, err := json.Marshal(task)

		if err != nil {
			return err
		}

		return client.redis.LPush(ctx, QueueName, taskBytes).Err() // Err() returns error value for verification of sucess
}