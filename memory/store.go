package memory

import (
	"context"
	"strings"
	"sync"
	"time"
)

// MemoryEntry represents a cross-session memory record for a user.
type MemoryEntry struct {
	ID        string
	UserID    string
	Summary   string
	Tags      []string
	CreatedAt time.Time
}

// MemoryStore persists searchable memories across sessions, scoped per user.
type MemoryStore interface {
	Save(ctx context.Context, userID string, entry MemoryEntry) error
	Search(ctx context.Context, userID string, query string, limit int) ([]MemoryEntry, error)
}

// InMemoryMemoryStore is a default in-memory implementation of MemoryStore.
type InMemoryMemoryStore struct {
	mu      sync.RWMutex
	entries []MemoryEntry
}

func NewInMemoryMemoryStore() *InMemoryMemoryStore {
	return &InMemoryMemoryStore{}
}

func (s *InMemoryMemoryStore) Save(_ context.Context, userID string, entry MemoryEntry) error {
	s.mu.Lock()
	entry.UserID = userID
	s.entries = append(s.entries, entry)
	s.mu.Unlock()
	return nil
}

func (s *InMemoryMemoryStore) Search(_ context.Context, userID string, query string, limit int) ([]MemoryEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(query)
	var results []MemoryEntry

	for _, e := range s.entries {
		if e.UserID != userID {
			continue
		}
		if matchesEntry(e, q) {
			results = append(results, e)
		}
	}

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

func matchesEntry(e MemoryEntry, query string) bool {
	if strings.Contains(strings.ToLower(e.Summary), query) {
		return true
	}
	for _, tag := range e.Tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}
