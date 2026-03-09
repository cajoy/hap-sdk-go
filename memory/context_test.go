package memory

import (
	"sync"
	"testing"
)

func TestContext_SetGet(t *testing.T) {
	c := NewContext()
	c.Set("key", "value")

	v, ok := c.Get("key")
	if !ok {
		t.Fatal("expected key to exist")
	}
	if v != "value" {
		t.Fatalf("expected value, got %v", v)
	}
}

func TestContext_GetMissing(t *testing.T) {
	c := NewContext()
	_, ok := c.Get("nope")
	if ok {
		t.Fatal("expected key to not exist")
	}
}

func TestContext_Delete(t *testing.T) {
	c := NewContext()
	c.Set("key", "value")
	c.Delete("key")

	_, ok := c.Get("key")
	if ok {
		t.Fatal("expected key to be deleted")
	}
}

func TestContext_Clear(t *testing.T) {
	c := NewContext()
	c.Set("a", 1)
	c.Set("b", 2)
	c.Clear()

	if _, ok := c.Get("a"); ok {
		t.Fatal("expected a to be cleared")
	}
	if _, ok := c.Get("b"); ok {
		t.Fatal("expected b to be cleared")
	}
}

func TestContext_Concurrent(t *testing.T) {
	c := NewContext()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			c.Set("key", n)
			c.Get("key")
			c.Delete("key")
		}(i)
	}
	wg.Wait()
}
