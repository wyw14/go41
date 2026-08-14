package event

import "errors"

var ErrInvalid = errors.New("invalid webhookledger value")

func Validate(e WebhookEvent) error {
	if e.ID == "" {
		return ErrInvalid
	}
	if e.Priority < 0 {
		return ErrInvalid
	}
	return nil
}
