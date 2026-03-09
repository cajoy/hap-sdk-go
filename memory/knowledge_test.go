package memory

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalKnowledgeStore_IndexAndQuery(t *testing.T) {
	dir := t.TempDir()

	writeTestMD(t, dir, "guide.md", "# Getting Started\n\nThis guide explains how to build agents with HAP.")
	writeTestMD(t, dir, "api.md", "# API Reference\n\nThe API provides endpoints for agent management.")

	s := NewLocalKnowledgeStore(dir)
	ctx := context.Background()

	if err := s.Index(ctx, nil); err != nil {
		t.Fatal(err)
	}

	results, err := s.Query(ctx, "agent", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

func TestLocalKnowledgeStore_QueryRanked(t *testing.T) {
	dir := t.TempDir()

	writeTestMD(t, dir, "a.md", "# A\n\nagent agent agent")
	writeTestMD(t, dir, "b.md", "# B\n\nagent once")

	s := NewLocalKnowledgeStore(dir)
	ctx := context.Background()
	s.Index(ctx, nil)

	results, _ := s.Query(ctx, "agent", 10)
	if len(results) < 2 {
		t.Fatal("expected at least 2 results")
	}
	if results[0].Score <= results[1].Score {
		t.Fatal("expected first result to have higher score")
	}
}

func TestLocalKnowledgeStore_QueryWithLimit(t *testing.T) {
	dir := t.TempDir()

	writeTestMD(t, dir, "a.md", "# A\n\nkeyword")
	writeTestMD(t, dir, "b.md", "# B\n\nkeyword")
	writeTestMD(t, dir, "c.md", "# C\n\nkeyword")

	s := NewLocalKnowledgeStore(dir)
	ctx := context.Background()
	s.Index(ctx, nil)

	results, _ := s.Query(ctx, "keyword", 2)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
}

func TestLocalKnowledgeStore_IndexExplicitDocs(t *testing.T) {
	s := NewLocalKnowledgeStore("")
	ctx := context.Background()

	docs := []Document{
		{ID: "1", Title: "Test", Content: "hello world"},
	}
	if err := s.Index(ctx, docs); err != nil {
		t.Fatal(err)
	}

	results, _ := s.Query(ctx, "hello", 10)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
}

func writeTestMD(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
