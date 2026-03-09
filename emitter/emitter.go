package emitter

import (
	"encoding/json"
	"io"
	"os"
	"sync"
)

// marshalJSON is a package-level helper to avoid import cycles in custom marshalers.
var marshalJSON = json.Marshal

// Option configures an Emitter.
type Option func(*Emitter)

// WithWriter sets the output writer for the emitter.
func WithWriter(w io.Writer) Option {
	return func(e *Emitter) {
		e.w = w
	}
}

// Emitter writes JSONL events to an io.Writer.
type Emitter struct {
	mu sync.Mutex
	w  io.Writer
}

// New creates a new Emitter. By default it writes to os.Stdout.
func New(opts ...Option) *Emitter {
	e := &Emitter{w: os.Stdout}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Emit marshals the event to JSON and writes it as a single line.
func (e *Emitter) Emit(event interface{}) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	data = append(data, '\n')

	e.mu.Lock()
	defer e.mu.Unlock()
	_, err = e.w.Write(data)
	return err
}
