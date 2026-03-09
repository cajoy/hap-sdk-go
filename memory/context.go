package memory

import "sync"

// Context is a thread-safe ephemeral key-value store for per-invocation data.
// It dies when the invocation ends — not pluggable, always in-memory.
type Context struct {
	mu   sync.RWMutex
	data map[string]interface{}
}

func NewContext() *Context {
	return &Context{data: make(map[string]interface{})}
}

func (c *Context) Set(key string, value interface{}) {
	c.mu.Lock()
	c.data[key] = value
	c.mu.Unlock()
}

func (c *Context) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	v, ok := c.data[key]
	c.mu.RUnlock()
	return v, ok
}

func (c *Context) Delete(key string) {
	c.mu.Lock()
	delete(c.data, key)
	c.mu.Unlock()
}

func (c *Context) Clear() {
	c.mu.Lock()
	c.data = make(map[string]interface{})
	c.mu.Unlock()
}
