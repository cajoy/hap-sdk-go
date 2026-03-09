package memory

import (
	"context"
	"fmt"
	"sync"
)

// StateStore is a scoped key-value store for per-session state.
// Scope prefixes: "session:", "user:", "app:", "temp:"
type StateStore interface {
	Get(ctx context.Context, scope, key string) (interface{}, error)
	Set(ctx context.Context, scope, key string, value interface{}) error
	Delete(ctx context.Context, scope, key string) error
}

// InMemoryStateStore is a default in-memory implementation of StateStore.
type InMemoryStateStore struct {
	mu     sync.RWMutex
	scopes map[string]map[string]interface{}
}

func NewInMemoryStateStore() *InMemoryStateStore {
	return &InMemoryStateStore{
		scopes: make(map[string]map[string]interface{}),
	}
}

func (s *InMemoryStateStore) Get(_ context.Context, scope, key string) (interface{}, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	bucket, ok := s.scopes[scope]
	if !ok {
		return nil, fmt.Errorf("key %q not found in scope %q", key, scope)
	}
	v, ok := bucket[key]
	if !ok {
		return nil, fmt.Errorf("key %q not found in scope %q", key, scope)
	}
	return v, nil
}

func (s *InMemoryStateStore) Set(_ context.Context, scope, key string, value interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.scopes[scope] == nil {
		s.scopes[scope] = make(map[string]interface{})
	}
	s.scopes[scope][key] = value
	return nil
}

func (s *InMemoryStateStore) Delete(_ context.Context, scope, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket, ok := s.scopes[scope]
	if !ok {
		return nil
	}
	delete(bucket, key)
	return nil
}
