package truenas

import (
	"context"
	"errors"
	"testing"
)

func TestMockServiceService_ImplementsInterface(t *testing.T) {
	var _ ServiceServiceAPI = (*ServiceService)(nil)
	var _ ServiceServiceAPI = (*MockServiceService)(nil)
}

func TestMockServiceService_DefaultsToNil(t *testing.T) {
	mock := &MockServiceService{}
	ctx := context.Background()

	if svc, err := mock.Get(ctx, "nfs"); svc != nil || err != nil {
		t.Errorf("Get: expected nil, nil; got %v, %v", svc, err)
	}
	if svcs, err := mock.List(ctx); svcs != nil || err != nil {
		t.Errorf("List: expected nil, nil; got %v, %v", svcs, err)
	}
	for name, fn := range map[string]func() error{
		"SetEnable": func() error { return mock.SetEnable(ctx, "nfs", true) },
		"Start":     func() error { return mock.Start(ctx, "nfs") },
		"Stop":      func() error { return mock.Stop(ctx, "nfs") },
		"Restart":   func() error { return mock.Restart(ctx, "nfs") },
		"Reload":    func() error { return mock.Reload(ctx, "nfs") },
	} {
		if err := fn(); err != nil {
			t.Errorf("%s: expected nil, got %v", name, err)
		}
	}
}

func TestMockServiceService_CallsFuncs(t *testing.T) {
	var got []string
	record := func(op string) func(ctx context.Context, name string) error {
		return func(ctx context.Context, name string) error {
			got = append(got, op+":"+name)
			return nil
		}
	}
	mock := &MockServiceService{
		GetFunc: func(ctx context.Context, name string) (*Service, error) {
			return &Service{Name: name}, nil
		},
		ListFunc: func(ctx context.Context) ([]Service, error) {
			return []Service{{Name: "nfs"}}, nil
		},
		SetEnableFunc: func(ctx context.Context, name string, enable bool) error {
			if !enable {
				return errors.New("expected enable=true")
			}
			got = append(got, "enable:"+name)
			return nil
		},
		StartFunc:   record("start"),
		StopFunc:    record("stop"),
		RestartFunc: record("restart"),
		ReloadFunc:  record("reload"),
	}
	ctx := context.Background()

	if svc, _ := mock.Get(ctx, "nfs"); svc.Name != "nfs" {
		t.Errorf("Get: got %v", svc)
	}
	if svcs, _ := mock.List(ctx); len(svcs) != 1 {
		t.Errorf("List: got %v", svcs)
	}
	_ = mock.SetEnable(ctx, "nfs", true)
	_ = mock.Start(ctx, "nfs")
	_ = mock.Stop(ctx, "nfs")
	_ = mock.Restart(ctx, "nfs")
	_ = mock.Reload(ctx, "nfs")

	want := []string{"enable:nfs", "start:nfs", "stop:nfs", "restart:nfs", "reload:nfs"}
	if len(got) != len(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("call %d: expected %s, got %s", i, want[i], got[i])
		}
	}
}
