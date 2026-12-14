package truenas

import (
	"context"
	"testing"
)

func TestMockSnapshotTaskService_ImplementsInterface(t *testing.T) {
	var _ SnapshotTaskServiceAPI = (*SnapshotTaskService)(nil)
	var _ SnapshotTaskServiceAPI = (*MockSnapshotTaskService)(nil)
}

func TestMockSnapshotTaskService_DefaultsToNil(t *testing.T) {
	mock := &MockSnapshotTaskService{}
	ctx := context.Background()

	if task, err := mock.Create(ctx, CreateSnapshotTaskOpts{}); task != nil || err != nil {
		t.Errorf("Create: expected nil, nil; got %v, %v", task, err)
	}
	if task, err := mock.Get(ctx, 1); task != nil || err != nil {
		t.Errorf("Get: expected nil, nil; got %v, %v", task, err)
	}
	if tasks, err := mock.List(ctx); tasks != nil || err != nil {
		t.Errorf("List: expected nil, nil; got %v, %v", tasks, err)
	}
	if task, err := mock.Update(ctx, 1, UpdateSnapshotTaskOpts{}); task != nil || err != nil {
		t.Errorf("Update: expected nil, nil; got %v, %v", task, err)
	}
	if err := mock.Delete(ctx, 1, false); err != nil {
		t.Errorf("Delete: expected nil, got %v", err)
	}
	if err := mock.Run(ctx, 1); err != nil {
		t.Errorf("Run: expected nil, got %v", err)
	}
}

func TestMockSnapshotTaskService_CallsFuncs(t *testing.T) {
	calls := 0
	mock := &MockSnapshotTaskService{
		CreateFunc: func(ctx context.Context, opts CreateSnapshotTaskOpts) (*SnapshotTask, error) {
			calls++
			return &SnapshotTask{Dataset: opts.Dataset}, nil
		},
		GetFunc: func(ctx context.Context, id int64) (*SnapshotTask, error) {
			calls++
			return &SnapshotTask{ID: id}, nil
		},
		ListFunc: func(ctx context.Context) ([]SnapshotTask, error) {
			calls++
			return []SnapshotTask{{ID: 1}}, nil
		},
		UpdateFunc: func(ctx context.Context, id int64, opts UpdateSnapshotTaskOpts) (*SnapshotTask, error) {
			calls++
			return &SnapshotTask{ID: id, Dataset: opts.Dataset}, nil
		},
		DeleteFunc: func(ctx context.Context, id int64, fixate bool) error {
			calls++
			return nil
		},
		RunFunc: func(ctx context.Context, id int64) error {
			calls++
			return nil
		},
	}
	ctx := context.Background()

	if task, _ := mock.Create(ctx, CreateSnapshotTaskOpts{Dataset: "tank"}); task.Dataset != "tank" {
		t.Errorf("Create: got %v", task)
	}
	if task, _ := mock.Get(ctx, 4); task.ID != 4 {
		t.Errorf("Get: got %v", task)
	}
	if tasks, _ := mock.List(ctx); len(tasks) != 1 {
		t.Errorf("List: got %v", tasks)
	}
	opts := UpdateSnapshotTaskOpts{CreateSnapshotTaskOpts: CreateSnapshotTaskOpts{Dataset: "tank/a"}}
	if task, _ := mock.Update(ctx, 5, opts); task.ID != 5 || task.Dataset != "tank/a" {
		t.Errorf("Update: got %v", task)
	}
	_ = mock.Delete(ctx, 5, true)
	_ = mock.Run(ctx, 5)
	if calls != 6 {
		t.Errorf("expected 6 calls, got %d", calls)
	}
}
