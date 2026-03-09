package memory

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Document represents a knowledge base document.
type Document struct {
	ID      string
	Title   string
	Content string
	Source  string
	Score   float64
}

// KnowledgeStore indexes and queries a knowledge base.
type KnowledgeStore interface {
	Index(ctx context.Context, docs []Document) error
	Query(ctx context.Context, query string, limit int) ([]Document, error)
}

// LocalKnowledgeStore reads markdown files from a directory and provides keyword search.
type LocalKnowledgeStore struct {
	dir  string
	mu   sync.RWMutex
	docs []Document
}

func NewLocalKnowledgeStore(dir string) *LocalKnowledgeStore {
	return &LocalKnowledgeStore{dir: dir}
}

func (s *LocalKnowledgeStore) Index(_ context.Context, docs []Document) error {
	if docs != nil {
		s.mu.Lock()
		s.docs = append(s.docs, docs...)
		s.mu.Unlock()
		return nil
	}

	// Read .md files from directory
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return err
	}

	var indexed []Document
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(s.dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		content := string(data)
		title := extractTitle(content)
		indexed = append(indexed, Document{
			ID:      entry.Name(),
			Title:   title,
			Content: content,
			Source:  path,
		})
	}

	s.mu.Lock()
	s.docs = indexed
	s.mu.Unlock()
	return nil
}

func (s *LocalKnowledgeStore) Query(_ context.Context, query string, limit int) ([]Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keywords := strings.Fields(strings.ToLower(query))
	if len(keywords) == 0 {
		return nil, nil
	}

	type scored struct {
		doc   Document
		score float64
	}
	var results []scored

	for _, doc := range s.docs {
		lower := strings.ToLower(doc.Title + " " + doc.Content)
		var total float64
		for _, kw := range keywords {
			total += float64(strings.Count(lower, kw))
		}
		if total > 0 {
			d := doc
			d.Score = total
			results = append(results, scored{doc: d, score: total})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	out := make([]Document, len(results))
	for i, r := range results {
		out[i] = r.doc
	}
	return out, nil
}

func extractTitle(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return ""
}
