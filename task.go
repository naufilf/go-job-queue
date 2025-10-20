package main

import (
	"encoding/json"
	"github.com/google/uuid"
)

// Job to be executed (task)
type Task struct {
	ID string
	Type string
	Payload []byte
}

func NewEmailTask(recipient, body string) (*Task, error) {
	payload, err := json.Marshal(map[string]string{
		"recipient": recipient,
		"body": body,
	})

	if err != nil {
		return nil, err // task, err
	}

	return &Task{
		ID: uuid.NewString(),
		Type: "email:send",
		Payload: payload,
	}, nil
}