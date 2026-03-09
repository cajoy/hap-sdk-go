package agent

import (
	"context"
	"fmt"
	"os"

	"github.com/cajoy/hap-sdk-go/llm"
	"github.com/cajoy/hap-sdk-go/memory"
)

// Tool represents a callable tool (go-adk function or MCP).
type Tool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, input map[string]interface{}) (interface{}, error)
}

// Handler processes incoming messages/tasks.
type Handler interface {
	Name() string
	Handle(ctx *Context, msg Message) error
}

// Message represents an incoming message (chat or A2A task).
type Message struct {
	ID     string
	Type   string // "chat", "task", "query"
	UserID string
	Text   string
	Data   map[string]interface{}
}

// Context provides access to agent services during handler execution.
type Context struct {
	context.Context
	agent     *Agent
	state     memory.StateStore
	memStore  memory.MemoryStore
	knowledge memory.KnowledgeStore
	llm       *llm.Client
}

// State returns the state store.
func (c *Context) State() memory.StateStore { return c.state }

// Memory returns the memory store.
func (c *Context) Memory() memory.MemoryStore { return c.memStore }

// Knowledge returns the knowledge store.
func (c *Context) Knowledge() memory.KnowledgeStore { return c.knowledge }

// LLM returns the LLM client.
func (c *Context) LLM() *llm.Client { return c.llm }

// Reply sends a response back via stderr (stdout is reserved for JSONL events).
func (c *Context) Reply(text string) error {
	fmt.Fprintln(os.Stderr, text)
	return nil
}

// Emit emits a JSONL event via the agent's emitter.
func (c *Context) Emit(event interface{}) error {
	if c.agent != nil && c.agent.emitter != nil {
		return c.agent.emitter.Emit(event)
	}
	return nil
}
