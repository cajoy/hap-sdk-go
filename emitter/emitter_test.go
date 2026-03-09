package emitter

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestEventConstructors(t *testing.T) {
	tests := []struct {
		name      string
		event     interface{}
		wantType  string
		checkJSON func(t *testing.T, m map[string]interface{})
	}{
		{
			name:     "AgentStarted",
			event:    NewAgentStarted(),
			wantType: AgentStarted,
		},
		{
			name:     "AgentReady",
			event:    NewAgentReady(),
			wantType: AgentReady,
		},
		{
			name:     "AgentHeartbeat",
			event:    NewAgentHeartbeat(30 * time.Second),
			wantType: AgentHeartbeat,
			checkJSON: func(t *testing.T, m map[string]interface{}) {
				uptime, ok := m["uptime"].(float64)
				if !ok {
					t.Fatal("uptime field missing or not a number")
				}
				if uptime != 30.0 {
					t.Errorf("uptime = %v, want 30", uptime)
				}
			},
		},
		{
			name:     "AgentStopped",
			event:    NewAgentStopped("shutdown"),
			wantType: AgentStopped,
			checkJSON: func(t *testing.T, m map[string]interface{}) {
				if m["reason"] != "shutdown" {
					t.Errorf("reason = %v, want shutdown", m["reason"])
				}
			},
		},
		{
			name:     "AgentError",
			event:    NewAgentError("something broke", true),
			wantType: AgentError,
			checkJSON: func(t *testing.T, m map[string]interface{}) {
				if m["error"] != "something broke" {
					t.Errorf("error = %v, want 'something broke'", m["error"])
				}
				if m["fatal"] != true {
					t.Errorf("fatal = %v, want true", m["fatal"])
				}
			},
		},
		{
			name:     "TaskStarted",
			event:    NewTaskStarted("task-1"),
			wantType: TaskStarted,
			checkJSON: func(t *testing.T, m map[string]interface{}) {
				if m["task_id"] != "task-1" {
					t.Errorf("task_id = %v, want task-1", m["task_id"])
				}
			},
		},
		{
			name:     "TaskProgress",
			event:    NewTaskProgress("task-1", "halfway", 0.5),
			wantType: TaskProgress,
			checkJSON: func(t *testing.T, m map[string]interface{}) {
				if m["task_id"] != "task-1" {
					t.Errorf("task_id = %v, want task-1", m["task_id"])
				}
				if m["message"] != "halfway" {
					t.Errorf("message = %v, want halfway", m["message"])
				}
				if m["progress"] != 0.5 {
					t.Errorf("progress = %v, want 0.5", m["progress"])
				}
			},
		},
		{
			name:     "TaskCompleted",
			event:    NewTaskCompleted("task-1", map[string]string{"output": "done"}),
			wantType: TaskCompleted,
			checkJSON: func(t *testing.T, m map[string]interface{}) {
				if m["task_id"] != "task-1" {
					t.Errorf("task_id = %v, want task-1", m["task_id"])
				}
				result, ok := m["result"].(map[string]interface{})
				if !ok {
					t.Fatal("result field missing or not an object")
				}
				if result["output"] != "done" {
					t.Errorf("result.output = %v, want done", result["output"])
				}
			},
		},
		{
			name:     "TaskFailed",
			event:    NewTaskFailed("task-1", "timeout"),
			wantType: TaskFailed,
			checkJSON: func(t *testing.T, m map[string]interface{}) {
				if m["task_id"] != "task-1" {
					t.Errorf("task_id = %v, want task-1", m["task_id"])
				}
				if m["error"] != "timeout" {
					t.Errorf("error = %v, want timeout", m["error"])
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.event)
			if err != nil {
				t.Fatalf("Marshal error: %v", err)
			}

			var m map[string]interface{}
			if err := json.Unmarshal(data, &m); err != nil {
				t.Fatalf("Unmarshal error: %v", err)
			}

			if m["event"] != tt.wantType {
				t.Errorf("event type = %v, want %v", m["event"], tt.wantType)
			}

			ts, ok := m["ts"].(string)
			if !ok || ts == "" {
				t.Error("timestamp missing or empty")
			}
			if _, err := time.Parse(time.RFC3339, ts); err != nil {
				t.Errorf("timestamp not RFC3339: %v", err)
			}

			if tt.checkJSON != nil {
				tt.checkJSON(t, m)
			}
		})
	}
}

func TestEmitterWritesJSONL(t *testing.T) {
	var buf bytes.Buffer
	e := New(WithWriter(&buf))

	if err := e.Emit(NewAgentStarted()); err != nil {
		t.Fatalf("Emit error: %v", err)
	}
	if err := e.Emit(NewTaskStarted("t1")); err != nil {
		t.Fatalf("Emit error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d lines, want 2", len(lines))
	}

	for i, line := range lines {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("line %d: invalid JSON: %v", i, err)
		}
	}
}

func TestEmitterConcurrency(t *testing.T) {
	var buf bytes.Buffer
	e := New(WithWriter(&buf))

	var wg sync.WaitGroup
	n := 100
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_ = e.Emit(NewAgentHeartbeat(time.Second))
		}()
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != n {
		t.Errorf("got %d lines, want %d", len(lines), n)
	}

	for i, line := range lines {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("line %d: invalid JSON: %v", i, err)
		}
	}
}
