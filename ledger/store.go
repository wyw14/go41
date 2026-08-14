package ledger

import (
	"example.com/go41/event"
	"sync"
)

type Store struct {
	mu    sync.RWMutex
	items map[string]event.WebhookEvent
}

func New() *Store { return &Store{items: make(map[string]event.WebhookEvent)} }

func (s *Store) Save(e event.WebhookEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (event.WebhookEvent, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
