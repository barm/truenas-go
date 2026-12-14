package truenas

import (
	"context"
	"encoding/json"
	"fmt"
)

// SnapshotTask is the user-facing representation of a TrueNAS periodic
// snapshot task.
type SnapshotTask struct {
	ID            int64
	Dataset       string
	Recursive     bool
	LifetimeValue int64
	// LifetimeUnit is one of HOUR, DAY, WEEK, MONTH, YEAR.
	LifetimeUnit string
	Enabled      bool
	Exclude      []string
	NamingSchema string
	AllowEmpty   bool
	Schedule     SnapshotTaskSchedule
	VMwareSync   bool
	// State is the task's last run state (e.g. "FINISHED", "PENDING"), or ""
	// when the API does not report one.
	State string
}

// SnapshotTaskSchedule is a cron schedule plus the daily window
// (Begin/End, "HH:MM") in which snapshots may be taken.
type SnapshotTaskSchedule struct {
	Minute string
	Hour   string
	Dom    string
	Month  string
	Dow    string
	Begin  string
	End    string
}

// CreateSnapshotTaskOpts contains options for creating a periodic snapshot task.
// Empty NamingSchema, LifetimeUnit and schedule Begin/End are omitted so the
// API applies its defaults; a zero LifetimeValue is omitted likewise.
type CreateSnapshotTaskOpts struct {
	Dataset       string
	Recursive     bool
	LifetimeValue int64
	LifetimeUnit  string
	Enabled       bool
	Exclude       []string
	NamingSchema  string
	AllowEmpty    bool
	Schedule      SnapshotTaskSchedule
}

// UpdateSnapshotTaskOpts contains options for updating a periodic snapshot task.
// All fields are sent on update, with the same omissions as create.
type UpdateSnapshotTaskOpts struct {
	CreateSnapshotTaskOpts
	// FixateRemovalDate keeps the removal date of existing snapshots when the
	// retention changes, instead of applying the new retention to them.
	FixateRemovalDate bool
}

// SnapshotTaskService provides typed methods for the pool.snapshottask.* API namespace.
type SnapshotTaskService struct {
	client  Caller
	version Version
}

// NewSnapshotTaskService creates a new SnapshotTaskService.
func NewSnapshotTaskService(c Caller, v Version) *SnapshotTaskService {
	return &SnapshotTaskService{client: c, version: v}
}

// Create creates a periodic snapshot task and returns the full object.
func (s *SnapshotTaskService) Create(ctx context.Context, opts CreateSnapshotTaskOpts) (*SnapshotTask, error) {
	result, err := s.client.Call(ctx, "pool.snapshottask.create", snapshotTaskOptsToParams(opts))
	if err != nil {
		return nil, err
	}
	return parseSnapshotTask(result, "create")
}

// Get returns a periodic snapshot task by ID, or nil if not found.
func (s *SnapshotTaskService) Get(ctx context.Context, id int64) (*SnapshotTask, error) {
	result, err := s.client.Call(ctx, "pool.snapshottask.get_instance", id)
	if err != nil {
		if isNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	return parseSnapshotTask(result, "get_instance")
}

// List returns all periodic snapshot tasks.
func (s *SnapshotTaskService) List(ctx context.Context) ([]SnapshotTask, error) {
	result, err := s.client.Call(ctx, "pool.snapshottask.query", nil)
	if err != nil {
		return nil, err
	}

	var responses []SnapshotTaskResponse
	if err := json.Unmarshal(result, &responses); err != nil {
		return nil, fmt.Errorf("parse query response: %w", err)
	}

	tasks := make([]SnapshotTask, len(responses))
	for i, resp := range responses {
		tasks[i] = snapshotTaskFromResponse(resp)
	}
	return tasks, nil
}

// Update updates a periodic snapshot task and returns the full object.
func (s *SnapshotTaskService) Update(ctx context.Context, id int64, opts UpdateSnapshotTaskOpts) (*SnapshotTask, error) {
	params := snapshotTaskOptsToParams(opts.CreateSnapshotTaskOpts)
	if opts.FixateRemovalDate {
		params["fixate_removal_date"] = true
	}
	result, err := s.client.Call(ctx, "pool.snapshottask.update", []any{id, params})
	if err != nil {
		return nil, err
	}
	return parseSnapshotTask(result, "update")
}

// Delete deletes a periodic snapshot task by ID. When fixateRemovalDate is
// true, snapshots the task already took keep their computed removal date;
// otherwise they are no longer subject to the task's retention.
func (s *SnapshotTaskService) Delete(ctx context.Context, id int64, fixateRemovalDate bool) error {
	_, err := s.client.Call(ctx, "pool.snapshottask.delete", []any{id, map[string]any{
		"fixate_removal_date": fixateRemovalDate,
	}})
	return err
}

// Run starts a periodic snapshot task now. The snapshot is taken in the
// background; Run does not wait for it.
func (s *SnapshotTaskService) Run(ctx context.Context, id int64) error {
	_, err := s.client.Call(ctx, "pool.snapshottask.run", id)
	return err
}

func parseSnapshotTask(result json.RawMessage, op string) (*SnapshotTask, error) {
	var resp SnapshotTaskResponse
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("parse %s response: %w", op, err)
	}
	task := snapshotTaskFromResponse(resp)
	return &task, nil
}

// snapshotTaskOptsToParams converts CreateSnapshotTaskOpts to API parameters.
func snapshotTaskOptsToParams(opts CreateSnapshotTaskOpts) map[string]any {
	schedule := map[string]any{
		"minute": opts.Schedule.Minute,
		"hour":   opts.Schedule.Hour,
		"dom":    opts.Schedule.Dom,
		"month":  opts.Schedule.Month,
		"dow":    opts.Schedule.Dow,
	}
	if opts.Schedule.Begin != "" {
		schedule["begin"] = opts.Schedule.Begin
	}
	if opts.Schedule.End != "" {
		schedule["end"] = opts.Schedule.End
	}

	params := map[string]any{
		"dataset":     opts.Dataset,
		"recursive":   opts.Recursive,
		"enabled":     opts.Enabled,
		"exclude":     nonNilStrings(opts.Exclude),
		"allow_empty": opts.AllowEmpty,
		"schedule":    schedule,
	}
	if opts.LifetimeValue != 0 {
		params["lifetime_value"] = opts.LifetimeValue
	}
	if opts.LifetimeUnit != "" {
		params["lifetime_unit"] = opts.LifetimeUnit
	}
	if opts.NamingSchema != "" {
		params["naming_schema"] = opts.NamingSchema
	}
	return params
}

// snapshotTaskState extracts the state name from the API's free-form state.
// It is usually an object like {"state": "FINISHED", ...}, but may be a bare
// string or null.
func snapshotTaskState(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var obj struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil {
		return obj.State
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return str
	}
	return ""
}

// snapshotTaskFromResponse converts a wire-format SnapshotTaskResponse to a user-facing SnapshotTask.
func snapshotTaskFromResponse(resp SnapshotTaskResponse) SnapshotTask {
	return SnapshotTask{
		ID:            resp.ID,
		Dataset:       resp.Dataset,
		Recursive:     resp.Recursive,
		LifetimeValue: resp.LifetimeValue,
		LifetimeUnit:  resp.LifetimeUnit,
		Enabled:       resp.Enabled,
		Exclude:       nonNilStrings(resp.Exclude),
		NamingSchema:  resp.NamingSchema,
		AllowEmpty:    resp.AllowEmpty,
		Schedule: SnapshotTaskSchedule{
			Minute: resp.Schedule.Minute,
			Hour:   resp.Schedule.Hour,
			Dom:    resp.Schedule.Dom,
			Month:  resp.Schedule.Month,
			Dow:    resp.Schedule.Dow,
			Begin:  resp.Schedule.Begin,
			End:    resp.Schedule.End,
		},
		VMwareSync: resp.VMwareSync,
		State:      snapshotTaskState(resp.State),
	}
}
