package memory

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryMemoryStore_SaveAndSearch(t *testing.T) {
	s := NewInMemoryMemoryStore()
	ctx := context.Background()

	s.Save(ctx, "user1", MemoryEntry{
		ID:        "1",
		Summary:   "User prefers dark mode",
		Tags:      []string{"preferences", "ui"},
		CreatedAt: time.Now(),
	})

	results, err := s.Search(ctx, "user1", "dark", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].ID != "1" {
		t.Fatalf("expected entry 1, got %s", results[0].ID)
	}
}

func TestInMemoryMemoryStore_SearchFiltersByUser(t *testing.T) {
	s := NewInMemoryMemoryStore()
	ctx := context.Background()

	s.Save(ctx, "user1", MemoryEntry{ID: "1", Summary: "loves golang"})
	s.Save(ctx, "user2", MemoryEntry{ID: "2", Summary: "loves golang too"})

	results, _ := s.Search(ctx, "user1", "golang", 10)
	if len(results) != 1 {
		t.Fatalf("expected 1 result for user1, got %d", len(results))
	}
}

func TestInMemoryMemoryStore_SearchWithLimit(t *testing.T) {
	s := NewInMemoryMemoryStore()
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		s.Save(ctx, "u", MemoryEntry{ID: string(rune('a' + i)), Summary: "match this"})
	}

	results, _ := s.Search(ctx, "u", "match", 2)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

func TestInMemoryMemoryStore_SearchByTag(t *testing.T) {
	s := NewInMemoryMemoryStore()
	ctx := context.Background()

	s.Save(ctx, "u", MemoryEntry{ID: "1", Summary: "no match here", Tags: []string{"golang"}})

	results, _ := s.Search(ctx, "u", "golang", 10)
	if len(results) != 1 {
		t.Fatalf("expected 1 result from tag match, got %d", len(results))
	}
}
