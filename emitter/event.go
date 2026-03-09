package emitter

import "time"

// Event type constants.
const (
	AgentStarted   = "agent.started"
	AgentReady     = "agent.ready"
	AgentHeartbeat = "agent.heartbeat"
	AgentStopped   = "agent.stopped"
	AgentError     = "agent.error"
	TaskStarted    = "task.started"
	TaskProgress   = "task.progress"
	TaskCompleted  = "task.completed"
	TaskFailed     = "task.failed"
)

// BaseEvent contains fields common to all events.
type BaseEvent struct {
	Event     string                 `json:"event"`
	Timestamp time.Time              `json:"ts"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

type AgentStartedEvent struct {
	BaseEvent
}

type AgentReadyEvent struct {
	BaseEvent
}

type AgentHeartbeatEvent struct {
	BaseEvent
	Uptime time.Duration `json:"-"`
}

func (e AgentHeartbeatEvent) MarshalJSON() ([]byte, error) {
	type Alias AgentHeartbeatEvent
	type wire struct {
		Event     string                 `json:"event"`
		Timestamp time.Time              `json:"ts"`
		Data      map[string]interface{} `json:"data,omitempty"`
		Uptime    float64                `json:"uptime"`
	}
	return marshalJSON(wire{
		Event:     e.Event,
		Timestamp: e.Timestamp,
		Data:      e.Data,
		Uptime:    e.Uptime.Seconds(),
	})
}

type AgentStoppedEvent struct {
	BaseEvent
	Reason string `json:"reason"`
}

type AgentErrorEvent struct {
	BaseEvent
	Error string `json:"error"`
	Fatal bool   `json:"fatal"`
}

type TaskStartedEvent struct {
	BaseEvent
	TaskID string `json:"task_id"`
}

type TaskProgressEvent struct {
	BaseEvent
	TaskID   string  `json:"task_id"`
	Message  string  `json:"message"`
	Progress float64 `json:"progress"`
}

type TaskCompletedEvent struct {
	BaseEvent
	TaskID string      `json:"task_id"`
	Result interface{} `json:"result"`
}

type TaskFailedEvent struct {
	BaseEvent
	TaskID string `json:"task_id"`
	Error  string `json:"error"`
}

func now() time.Time {
	return time.Now().UTC()
}

func NewAgentStarted() AgentStartedEvent {
	return AgentStartedEvent{
		BaseEvent: BaseEvent{Event: AgentStarted, Timestamp: now()},
	}
}

func NewAgentReady() AgentReadyEvent {
	return AgentReadyEvent{
		BaseEvent: BaseEvent{Event: AgentReady, Timestamp: now()},
	}
}

func NewAgentHeartbeat(uptime time.Duration) AgentHeartbeatEvent {
	return AgentHeartbeatEvent{
		BaseEvent: BaseEvent{Event: AgentHeartbeat, Timestamp: now()},
		Uptime:    uptime,
	}
}

func NewAgentStopped(reason string) AgentStoppedEvent {
	return AgentStoppedEvent{
		BaseEvent: BaseEvent{Event: AgentStopped, Timestamp: now()},
		Reason:    reason,
	}
}

func NewAgentError(err string, fatal bool) AgentErrorEvent {
	return AgentErrorEvent{
		BaseEvent: BaseEvent{Event: AgentError, Timestamp: now()},
		Error:     err,
		Fatal:     fatal,
	}
}

func NewTaskStarted(taskID string) TaskStartedEvent {
	return TaskStartedEvent{
		BaseEvent: BaseEvent{Event: TaskStarted, Timestamp: now()},
		TaskID:    taskID,
	}
}

func NewTaskProgress(taskID, message string, progress float64) TaskProgressEvent {
	return TaskProgressEvent{
		BaseEvent: BaseEvent{Event: TaskProgress, Timestamp: now()},
		TaskID:    taskID,
		Message:   message,
		Progress:  progress,
	}
}

func NewTaskCompleted(taskID string, result interface{}) TaskCompletedEvent {
	return TaskCompletedEvent{
		BaseEvent: BaseEvent{Event: TaskCompleted, Timestamp: now()},
		TaskID:    taskID,
		Result:    result,
	}
}

func NewTaskFailed(taskID, err string) TaskFailedEvent {
	return TaskFailedEvent{
		BaseEvent: BaseEvent{Event: TaskFailed, Timestamp: now()},
		TaskID:    taskID,
		Error:     err,
	}
}
