package memory

import (
	"context"
	"testing"
)

func TestInMemoryStateStore_SetGetRoundtrip(t *testing.T) {
	s := NewInMemoryStateStore()
	ctx := context.Background()

	if err := s.Set(ctx, "session:", "count", 42); err != nil {
		t.Fatal(err)
	}

	v, err := s.Get(ctx, "session:", "count")
	if err != nil {
		t.Fatal(err)
	}
	if v != 42 {
		t.Fatalf("expected 42, got %v", v)
	}
}

func TestInMemoryStateStore_DifferentScopes(t *testing.T) {
	s := NewInMemoryStateStore()
	ctx := context.Background()

	s.Set(ctx, "session:", "name", "alice")
	s.Set(ctx, "user:", "name", "bob")

	v1, _ := s.Get(ctx, "session:", "name")
	v2, _ := s.Get(ctx, "user:", "name")

	if v1 != "alice" {
		t.Fatalf("expected alice, got %v", v1)
	}
	if v2 != "bob" {
		t.Fatalf("expected bob, got %v", v2)
	}
}

func TestInMemoryStateStore_GetMissing(t *testing.T) {
	s := NewInMemoryStateStore()
	ctx := context.Background()

	_, err := s.Get(ctx, "session:", "missing")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestInMemoryStateStore_Delete(t *testing.T) {
	s := NewInMemoryStateStore()
	ctx := context.Background()

	s.Set(ctx, "temp:", "x", "y")
	s.Delete(ctx, "temp:", "x")

	_, err := s.Get(ctx, "temp:", "x")
	if err == nil {
		t.Fatal("expected error after delete")
	}
}
