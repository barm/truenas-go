package truenas

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func sampleSnapshotTaskJSON() json.RawMessage {
	return json.RawMessage(`{
		"id": 2,
		"dataset": "nas/media",
		"recursive": true,
		"lifetime_value": 30,
		"lifetime_unit": "DAY",
		"enabled": true,
		"exclude": [],
		"naming_schema": "auto-%Y-%m-%d_%H-%M",
		"allow_empty": true,
		"schedule": {"minute": "0", "hour": "0", "dom": "*", "month": "*", "dow": "*", "begin": "00:00", "end": "23:59"},
		"vmware_sync": false,
		"state": {"state": "FINISHED", "datetime": {"$date": 1765584000000}}
	}`)
}

func sampleSnapshotTaskOpts() CreateSnapshotTaskOpts {
	return CreateSnapshotTaskOpts{
		Dataset:       "nas/media",
		Recursive:     true,
		LifetimeValue: 30,
		LifetimeUnit:  "DAY",
		Enabled:       true,
		NamingSchema:  "auto-%Y-%m-%d_%H-%M",
		AllowEmpty:    true,
		Schedule:      SnapshotTaskSchedule{Minute: "0", Hour: "0", Dom: "*", Month: "*", Dow: "*"},
	}
}

func TestSnapshotTaskService_Create(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "pool.snapshottask.create" {
				t.Errorf("expected pool.snapshottask.create, got %s", method)
			}
			want := map[string]any{
				"dataset":        "nas/media",
				"recursive":      true,
				"lifetime_value": int64(30),
				"lifetime_unit":  "DAY",
				"enabled":        true,
				"exclude":        []string{},
				"naming_schema":  "auto-%Y-%m-%d_%H-%M",
				"allow_empty":    true,
				"schedule":       map[string]any{"minute": "0", "hour": "0", "dom": "*", "month": "*", "dow": "*"},
			}
			if !reflect.DeepEqual(params, want) {
				t.Errorf("expected %v, got %v", want, params)
			}
			return sampleSnapshotTaskJSON(), nil
		},
	}

	task, err := NewSnapshotTaskService(mock, Version{}).Create(context.Background(), sampleSnapshotTaskOpts())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := &SnapshotTask{
		ID: 2, Dataset: "nas/media", Recursive: true, LifetimeValue: 30, LifetimeUnit: "DAY",
		Enabled: true, Exclude: []string{}, NamingSchema: "auto-%Y-%m-%d_%H-%M", AllowEmpty: true,
		Schedule: SnapshotTaskSchedule{Minute: "0", Hour: "0", Dom: "*", Month: "*", Dow: "*", Begin: "00:00", End: "23:59"},
		State:    "FINISHED",
	}
	if !reflect.DeepEqual(task, want) {
		t.Errorf("expected %+v, got %+v", want, task)
	}
}

func TestSnapshotTaskService_Create_OptionalFields(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			p := params.(map[string]any)
			for _, k := range []string{"lifetime_value", "lifetime_unit", "naming_schema"} {
				if _, ok := p[k]; ok {
					t.Errorf("expected %s omitted when zero", k)
				}
			}
			sched := p["schedule"].(map[string]any)
			if sched["begin"] != "08:00" || sched["end"] != "18:00" {
				t.Errorf("expected begin/end sent, got %v", sched)
			}
			if !reflect.DeepEqual(p["exclude"], []string{"nas/media/tmp"}) {
				t.Errorf("unexpected exclude %v", p["exclude"])
			}
			return sampleSnapshotTaskJSON(), nil
		},
	}
	_, err := NewSnapshotTaskService(mock, Version{}).Create(context.Background(), CreateSnapshotTaskOpts{
		Dataset:  "nas/media",
		Exclude:  []string{"nas/media/tmp"},
		Schedule: SnapshotTaskSchedule{Minute: "0", Hour: "*", Dom: "*", Month: "*", Dow: "*", Begin: "08:00", End: "18:00"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSnapshotTaskService_Create_Errors(t *testing.T) {
	for name, fn := range map[string]func(ctx context.Context, method string, params any) (json.RawMessage, error){
		"call": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
		"parse": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return json.RawMessage(`[]`), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewSnapshotTaskService(&mockCaller{callFunc: fn}, Version{}).Create(context.Background(), CreateSnapshotTaskOpts{}); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestSnapshotTaskService_Get(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "pool.snapshottask.get_instance" || params != int64(2) {
				t.Errorf("unexpected call %s %v", method, params)
			}
			return sampleSnapshotTaskJSON(), nil
		},
	}
	task, err := NewSnapshotTaskService(mock, Version{}).Get(context.Background(), 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != 2 || task.Dataset != "nas/media" {
		t.Errorf("unexpected task %+v", task)
	}
}

func TestSnapshotTaskService_Get_NotFound(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("[ENOENT] None: PeriodicSnapshotTask 9 does not exist")
		},
	}
	task, err := NewSnapshotTaskService(mock, Version{}).Get(context.Background(), 9)
	if err != nil || task != nil {
		t.Errorf("expected nil, nil; got %v, %v", task, err)
	}
}

func TestSnapshotTaskService_Get_Error(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("connection refused")
		},
	}
	if _, err := NewSnapshotTaskService(mock, Version{}).Get(context.Background(), 9); err == nil {
		t.Error("expected error")
	}
}

func TestSnapshotTaskService_List(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "pool.snapshottask.query" || params != nil {
				t.Errorf("unexpected call %s %v", method, params)
			}
			return json.RawMessage(`[` + string(sampleSnapshotTaskJSON()) + `, {"id": 3, "dataset": "nas/home", "state": null}]`), nil
		},
	}
	tasks, err := NewSnapshotTaskService(mock, Version{}).List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 2 || tasks[1].Dataset != "nas/home" || tasks[1].State != "" || tasks[1].Exclude == nil {
		t.Errorf("unexpected tasks %+v", tasks)
	}
}

func TestSnapshotTaskService_List_Errors(t *testing.T) {
	for name, fn := range map[string]func(ctx context.Context, method string, params any) (json.RawMessage, error){
		"call": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
		"parse": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return json.RawMessage(`{}`), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewSnapshotTaskService(&mockCaller{callFunc: fn}, Version{}).List(context.Background()); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestSnapshotTaskService_Update(t *testing.T) {
	for _, fixate := range []bool{false, true} {
		mock := &mockCaller{
			callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
				if method != "pool.snapshottask.update" {
					t.Errorf("expected pool.snapshottask.update, got %s", method)
				}
				args := params.([]any)
				if args[0] != int64(2) {
					t.Errorf("expected id 2, got %v", args[0])
				}
				p := args[1].(map[string]any)
				if p["dataset"] != "nas/media" {
					t.Errorf("unexpected params %v", p)
				}
				v, ok := p["fixate_removal_date"]
				if ok != fixate || (ok && v != true) {
					t.Errorf("fixate_removal_date: present=%v value=%v, want present=%v", ok, v, fixate)
				}
				return sampleSnapshotTaskJSON(), nil
			},
		}
		task, err := NewSnapshotTaskService(mock, Version{}).Update(context.Background(), 2, UpdateSnapshotTaskOpts{
			CreateSnapshotTaskOpts: sampleSnapshotTaskOpts(),
			FixateRemovalDate:      fixate,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if task.ID != 2 {
			t.Errorf("unexpected task %+v", task)
		}
	}
}

func TestSnapshotTaskService_Update_Error(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
	}
	if _, err := NewSnapshotTaskService(mock, Version{}).Update(context.Background(), 2, UpdateSnapshotTaskOpts{}); err == nil {
		t.Error("expected error")
	}
}

func TestSnapshotTaskService_Delete(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "pool.snapshottask.delete" {
				t.Errorf("expected pool.snapshottask.delete, got %s", method)
			}
			want := []any{int64(2), map[string]any{"fixate_removal_date": true}}
			if !reflect.DeepEqual(params, want) {
				t.Errorf("expected %v, got %v", want, params)
			}
			return json.RawMessage(`true`), nil
		},
	}
	if err := NewSnapshotTaskService(mock, Version{}).Delete(context.Background(), 2, true); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSnapshotTaskService_Run(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "pool.snapshottask.run" || params != int64(2) {
				t.Errorf("unexpected call %s %v", method, params)
			}
			return json.RawMessage(`null`), nil
		},
	}
	if err := NewSnapshotTaskService(mock, Version{}).Run(context.Background(), 2); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSnapshotTaskState(t *testing.T) {
	tests := map[string]struct {
		raw  json.RawMessage
		want string
	}{
		"empty":  {nil, ""},
		"null":   {json.RawMessage(`null`), ""},
		"object": {json.RawMessage(`{"state": "PENDING"}`), "PENDING"},
		"string": {json.RawMessage(`"RUNNING"`), "RUNNING"},
		"other":  {json.RawMessage(`42`), ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := snapshotTaskState(tt.raw); got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
