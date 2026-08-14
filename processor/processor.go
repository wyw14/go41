package processor

import (
	"context"
	"example.com/go41/event"
)

func Process(ctx context.Context, values []event.WebhookEvent, deliver func(event.WebhookEvent) error) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if _, ok := seen[value.ID]; ok {
			continue
		}
		seen[value.ID] = struct{}{}
		if err := event.Validate(value); err != nil {
			return err
		}
		if err := deliver(value.Clone()); err != nil {
			return err
		}
	}
	return nil
}
