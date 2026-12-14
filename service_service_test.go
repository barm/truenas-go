package truenas

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func TestServiceService_Get(t *testing.T) {
	mock := &mockAsyncCaller{mockCaller: mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "service.query" {
				t.Errorf("expected service.query, got %s", method)
			}
			want := [][]any{{"service", "=", "nfs"}}
			if !reflect.DeepEqual(params, want) {
				t.Errorf("expected filter %v, got %v", want, params)
			}
			return json.RawMessage(`[{"id": 9, "service": "nfs", "enable": true, "state": "RUNNING", "pids": [123]}]`), nil
		},
	}}
	svc, err := NewServiceService(mock, Version{}).Get(context.Background(), "nfs")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := &Service{ID: 9, Name: "nfs", Enable: true, State: "RUNNING", Pids: []int64{123}}
	if !reflect.DeepEqual(svc, want) {
		t.Errorf("expected %+v, got %+v", want, svc)
	}
	if !svc.Running() {
		t.Error("expected Running() true")
	}
}

func TestServiceService_Get_NotFound(t *testing.T) {
	mock := &mockAsyncCaller{mockCaller: mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return json.RawMessage(`[]`), nil
		},
	}}
	svc, err := NewServiceService(mock, Version{}).Get(context.Background(), "nope")
	if err != nil || svc != nil {
		t.Errorf("expected nil, nil; got %v, %v", svc, err)
	}
}

func TestServiceService_Get_Errors(t *testing.T) {
	for name, fn := range map[string]func(ctx context.Context, method string, params any) (json.RawMessage, error){
		"call": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
		"parse": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return json.RawMessage(`{}`), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			mock := &mockAsyncCaller{mockCaller: mockCaller{callFunc: fn}}
			if _, err := NewServiceService(mock, Version{}).Get(context.Background(), "nfs"); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestServiceService_List(t *testing.T) {
	mock := &mockAsyncCaller{mockCaller: mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "service.query" || params != nil {
				t.Errorf("unexpected call %s %v", method, params)
			}
			return json.RawMessage(`[{"id": 1, "service": "ssh", "enable": false, "state": "STOPPED", "pids": []},
				{"id": 9, "service": "nfs", "enable": true, "state": "RUNNING", "pids": [1]}]`), nil
		},
	}}
	svcs, err := NewServiceService(mock, Version{}).List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(svcs) != 2 || svcs[0].Name != "ssh" || svcs[0].Running() || svcs[1].Name != "nfs" {
		t.Errorf("unexpected services: %+v", svcs)
	}
}

func TestServiceService_List_Errors(t *testing.T) {
	for name, fn := range map[string]func(ctx context.Context, method string, params any) (json.RawMessage, error){
		"call": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
		"parse": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return json.RawMessage(`{}`), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			mock := &mockAsyncCaller{mockCaller: mockCaller{callFunc: fn}}
			if _, err := NewServiceService(mock, Version{}).List(context.Background()); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestServiceService_SetEnable(t *testing.T) {
	mock := &mockAsyncCaller{mockCaller: mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "service.update" {
				t.Errorf("expected service.update, got %s", method)
			}
			want := []any{"nfs", map[string]any{"enable": true}}
			if !reflect.DeepEqual(params, want) {
				t.Errorf("expected %v, got %v", want, params)
			}
			return json.RawMessage(`9`), nil
		},
	}}
	if err := NewServiceService(mock, Version{}).SetEnable(context.Background(), "nfs", true); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestServiceService_Control_25_10UsesServiceControlJob(t *testing.T) {
	for _, tt := range []struct {
		verb string
		fn   func(s *ServiceService) error
	}{
		{"START", func(s *ServiceService) error { return s.Start(context.Background(), "nfs") }},
		{"STOP", func(s *ServiceService) error { return s.Stop(context.Background(), "nfs") }},
		{"RESTART", func(s *ServiceService) error { return s.Restart(context.Background(), "nfs") }},
		{"RELOAD", func(s *ServiceService) error { return s.Reload(context.Background(), "nfs") }},
	} {
		t.Run(tt.verb, func(t *testing.T) {
			mock := &mockAsyncCaller{
				mockCaller: mockCaller{
					callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
						t.Errorf("unexpected Call(%s) on 25.10", method)
						return nil, nil
					},
				},
				callAndWaitFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
					if method != "service.control" {
						t.Errorf("expected service.control, got %s", method)
					}
					want := []any{tt.verb, "nfs", map[string]any{"silent": false}}
					if !reflect.DeepEqual(params, want) {
						t.Errorf("expected %v, got %v", want, params)
					}
					return json.RawMessage(`true`), nil
				},
			}
			if err := tt.fn(NewServiceService(mock, Version{Major: 25, Minor: 10})); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestServiceService_Control_LegacyMethods(t *testing.T) {
	for _, tt := range []struct {
		method string
		fn     func(s *ServiceService) error
	}{
		{"service.start", func(s *ServiceService) error { return s.Start(context.Background(), "nfs") }},
		{"service.stop", func(s *ServiceService) error { return s.Stop(context.Background(), "nfs") }},
		{"service.restart", func(s *ServiceService) error { return s.Restart(context.Background(), "nfs") }},
		{"service.reload", func(s *ServiceService) error { return s.Reload(context.Background(), "nfs") }},
	} {
		t.Run(tt.method, func(t *testing.T) {
			mock := &mockAsyncCaller{
				mockCaller: mockCaller{
					callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
						if method != tt.method {
							t.Errorf("expected %s, got %s", tt.method, method)
						}
						want := []any{"nfs", map[string]any{"silent": false}}
						if !reflect.DeepEqual(params, want) {
							t.Errorf("expected %v, got %v", want, params)
						}
						return json.RawMessage(`true`), nil
					},
				},
				callAndWaitFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
					t.Errorf("unexpected CallAndWait(%s) before 25.10", method)
					return nil, nil
				},
			}
			if err := tt.fn(NewServiceService(mock, Version{Major: 25, Minor: 4})); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestServiceService_Control_Errors(t *testing.T) {
	tests := []struct {
		name   string
		result json.RawMessage
		err    error
	}{
		{"call error", nil, errors.New("boom")},
		{"returned false", json.RawMessage(`false`), nil},
		{"unparseable", json.RawMessage(`{"x":1}`), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockAsyncCaller{
				callAndWaitFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
					return tt.result, tt.err
				},
			}
			if err := NewServiceService(mock, Version{Major: 25, Minor: 10}).Start(context.Background(), "nfs"); err == nil {
				t.Error("expected error")
			}
		})
	}
}
