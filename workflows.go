package qeetnotify

import (
	"context"
	"iter"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-notify-go/internal/pagination"
	"github.com/qeetgroup/qeet-notify-go/internal/transport"
	"github.com/qeetgroup/qeet-notify-go/internal/validation"
)

// WorkflowsService manages workflow definitions — the DAG journeys that an
// event fans out into.
type WorkflowsService struct{ t *transport.Transport }

// Workflow is a named, event-triggered DAG of steps.
type Workflow struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	TriggerEvent string           `json:"trigger_event"`
	Steps        []map[string]any `json:"steps"`
	IsActive     bool             `json:"is_active"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at"`
}

// WorkflowRun is one execution of a workflow for a subscriber.
type WorkflowRun struct {
	ID               string    `json:"id"`
	WorkflowID       string    `json:"workflow_id"`
	SubscriberID     *string   `json:"subscriber_id,omitempty"`
	TriggerEvent     string    `json:"trigger_event"`
	Status           string    `json:"status"`
	CurrentStepIndex int       `json:"current_step_index"`
	Error            *string   `json:"error,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// CreateWorkflowInput is the body of Workflows.Create. Name and TriggerEvent
// are required; Steps is the opaque DAG (trigger → branch → delay → channel →
// action) the workflow engine executes.
type CreateWorkflowInput struct {
	Name         string           `json:"name"`
	TriggerEvent string           `json:"trigger_event"`
	Steps        []map[string]any `json:"steps,omitempty"`
}

// UpdateWorkflowInput is the body of Workflows.Update. Nil fields are left
// unchanged.
type UpdateWorkflowInput struct {
	Name         *string          `json:"name,omitempty"`
	TriggerEvent *string          `json:"trigger_event,omitempty"`
	Steps        []map[string]any `json:"steps,omitempty"`
}

// WorkflowPage is one page of a Workflows.List call.
type WorkflowPage struct {
	Data  []Workflow
	Total int64
}

// List returns one page of workflows.
func (s *WorkflowsService) List(ctx context.Context, params ListParams) (*WorkflowPage, error) {
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Offset > 0 {
		q.Set("offset", strconv.Itoa(params.Offset))
	}
	var env struct {
		Workflows []Workflow `json:"workflows"`
		Total     int64      `json:"total"`
	}
	if err := s.t.Get(ctx, "/v1/workflows", transport.RequestOptions{Query: q}, &env); err != nil {
		return nil, err
	}
	return &WorkflowPage{Data: env.Workflows, Total: env.Total}, nil
}

// All iterates every workflow across pages (Go 1.23+ range-over-func).
func (s *WorkflowsService) All(ctx context.Context, params ListParams) iter.Seq2[Workflow, error] {
	size := params.Limit
	if size <= 0 {
		size = defaultPageSize
	}
	return pagination.Paginate(ctx, size, params.Offset, func(ctx context.Context, limit, offset int) ([]Workflow, error) {
		page, err := s.List(ctx, ListParams{Limit: limit, Offset: offset})
		if err != nil {
			return nil, err
		}
		return page.Data, nil
	})
}

// Get returns a single workflow by ID.
func (s *WorkflowsService) Get(ctx context.Context, id string) (*Workflow, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Workflow
	err := s.t.Get(ctx, "/v1/workflows/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// Create adds a workflow and returns its new ID.
func (s *WorkflowsService) Create(ctx context.Context, in CreateWorkflowInput) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	err := s.t.Post(ctx, "/v1/workflows", in, &out)
	return out.ID, err
}

// Update edits a workflow's name, trigger, or steps.
func (s *WorkflowsService) Update(ctx context.Context, id string, in UpdateWorkflowInput) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Put(ctx, "/v1/workflows/"+url.PathEscape(id), in, nil)
}

// Delete archives a workflow (sets it inactive).
func (s *WorkflowsService) Delete(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/workflows/"+url.PathEscape(id), nil)
}

// Activate sets a workflow to active so it processes new events.
func (s *WorkflowsService) Activate(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Post(ctx, "/v1/workflows/"+url.PathEscape(id)+"/activate", nil, nil)
}

// Pause sets a workflow to inactive.
func (s *WorkflowsService) Pause(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Post(ctx, "/v1/workflows/"+url.PathEscape(id)+"/pause", nil, nil)
}

// Runs returns the most recent runs of a workflow (limit defaults to 20 on the
// backend, max 100; pass 0 to use the default).
func (s *WorkflowsService) Runs(ctx context.Context, id string, limit int) ([]WorkflowRun, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var env struct {
		Runs []WorkflowRun `json:"runs"`
	}
	err := s.t.Get(ctx, "/v1/workflows/"+url.PathEscape(id)+"/runs", transport.RequestOptions{Query: q}, &env)
	return env.Runs, err
}
