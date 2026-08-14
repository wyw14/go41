package event

import "time"

type WebhookEvent struct {
	ID        string
	State     string
	Priority  int
	Enabled   bool
	Tags      map[string]string
	UpdatedAt time.Time
}

func (e WebhookEvent) Clone() WebhookEvent {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *WebhookEvent) AddTag(key, value string) {
	if e.Tags == nil {
		e.Tags = make(map[string]string)
	}
	e.Tags[key] = value
}
