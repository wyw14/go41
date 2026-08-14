package main

import (
	"context"
	"example.com/go41/event"
	"example.com/go41/processor"
	"fmt"
	"time"
)

func main() {
	v := event.WebhookEvent{ID: "demo", State: "new", UpdatedAt: time.Now()}
	err := processor.Process(context.Background(), []event.WebhookEvent{v}, func(got event.WebhookEvent) error { fmt.Println(got.ID); return nil })
	if err != nil {
		panic(err)
	}
}
