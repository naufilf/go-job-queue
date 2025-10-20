package main

import "context"

func main() {
	ctx := context.Background()
	worker := NewWorker()
	worker.Start(ctx)
}