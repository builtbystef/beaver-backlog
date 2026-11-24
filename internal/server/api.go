package server

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/sse"

	"github.com/builtbystef/beaver-backlog/internal/core"
)

// TaskBody is a task as the API returns it.
type TaskBody struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status" enum:"todo,in-progress,done,canceled"`
	Priority  string    `json:"priority" enum:"low,medium,high,critical"`
	Labels    []string  `json:"labels,omitempty"`
	Assignee  string    `json:"assignee,omitempty"`
	Parent    string    `json:"parent,omitempty"`
	BlockedBy []string  `json:"blocked_by,omitempty"`
	Blocked   bool      `json:"blocked"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
	Body      string    `json:"body"`
	Version   string    `json:"version" doc:"SHA-256 of the file bytes; send back on save and delete"`
}

// TaskInput is the writable part of a task.
type TaskInput struct {
	Title     string   `json:"title" minLength:"1"`
	Status    string   `json:"status,omitempty" enum:"todo,in-progress,done,canceled"`
	Priority  string   `json:"priority,omitempty" enum:"low,medium,high,critical"`
	Labels    []string `json:"labels,omitempty"`
	Assignee  string   `json:"assignee,omitempty"`
	Parent    string   `json:"parent,omitempty"`
	BlockedBy []string `json:"blocked_by,omitempty"`
	Body      string   `json:"body,omitempty"`
}

type (
	listOutput struct {
		Body struct {
			Tasks []TaskBody `json:"tasks"`
		}
	}
	taskOutput struct{ Body TaskBody }
	idInput    struct {
		ID string `path:"id"`
	}
	createInput struct{ Body TaskInput }
	updateInput struct {
		ID   string `path:"id"`
		Body struct {
			TaskInput
			Version string `json:"version"`
		}
	}
	deleteInput struct {
		ID      string `path:"id"`
		Version string `query:"version" required:"true"`
	}
)

// ChangedEvent is sent over SSE when anything in backlog/ changes.
type ChangedEvent struct{}

type handlers struct {
	backlog *core.Backlog
}

func (h *handlers) register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "listTasks", Method: http.MethodGet, Path: "/api/tasks",
	}, h.list)
	huma.Register(api, huma.Operation{
		OperationID: "getTask", Method: http.MethodGet, Path: "/api/tasks/{id}",
	}, h.get)
	huma.Register(api, huma.Operation{
		OperationID: "createTask", Method: http.MethodPost, Path: "/api/tasks",
		DefaultStatus: http.StatusCreated,
	}, h.create)
	huma.Register(api, huma.Operation{
		OperationID: "updateTask", Method: http.MethodPut, Path: "/api/tasks/{id}",
	}, h.update)
	huma.Register(api, huma.Operation{
		OperationID: "deleteTask", Method: http.MethodDelete, Path: "/api/tasks/{id}",
		DefaultStatus: http.StatusNoContent,
	}, h.delete)
	sse.Register(api, huma.Operation{
		OperationID: "events", Method: http.MethodGet, Path: "/api/events",
	}, map[string]any{"changed": ChangedEvent{}}, h.events)
}

func (h *handlers) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	return nil, huma.Error501NotImplemented("TODO")
}

func (h *handlers) get(ctx context.Context, in *idInput) (*taskOutput, error) {
	return nil, huma.Error501NotImplemented("TODO")
}

func (h *handlers) create(ctx context.Context, in *createInput) (*taskOutput, error) {
	return nil, huma.Error501NotImplemented("TODO")
}

// update returns 412 when the version is stale (core.ErrStale).
func (h *handlers) update(ctx context.Context, in *updateInput) (*taskOutput, error) {
	return nil, huma.Error501NotImplemented("TODO")
}

func (h *handlers) delete(ctx context.Context, in *deleteInput) (*struct{}, error) {
	return nil, huma.Error501NotImplemented("TODO")
}

func (h *handlers) events(ctx context.Context, _ *struct{}, send sse.Sender) {
	// TODO: subscribe to the debounced fsnotify broker; send ChangedEvent.
	<-ctx.Done()
}
