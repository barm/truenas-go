package truenas

import "context"

// ServiceServiceAPI defines the interface for system service operations.
type ServiceServiceAPI interface {
	Get(ctx context.Context, name string) (*Service, error)
	List(ctx context.Context) ([]Service, error)
	SetEnable(ctx context.Context, name string, enable bool) error
	Start(ctx context.Context, name string) error
	Stop(ctx context.Context, name string) error
	Restart(ctx context.Context, name string) error
	Reload(ctx context.Context, name string) error
}

// Compile-time checks.
var _ ServiceServiceAPI = (*ServiceService)(nil)
var _ ServiceServiceAPI = (*MockServiceService)(nil)

// MockServiceService is a test double for ServiceServiceAPI.
type MockServiceService struct {
	GetFunc       func(ctx context.Context, name string) (*Service, error)
	ListFunc      func(ctx context.Context) ([]Service, error)
	SetEnableFunc func(ctx context.Context, name string, enable bool) error
	StartFunc     func(ctx context.Context, name string) error
	StopFunc      func(ctx context.Context, name string) error
	RestartFunc   func(ctx context.Context, name string) error
	ReloadFunc    func(ctx context.Context, name string) error
}

func (m *MockServiceService) Get(ctx context.Context, name string) (*Service, error) {
	if m.GetFunc != nil {
		return m.GetFunc(ctx, name)
	}
	return nil, nil
}

func (m *MockServiceService) List(ctx context.Context) ([]Service, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx)
	}
	return nil, nil
}

func (m *MockServiceService) SetEnable(ctx context.Context, name string, enable bool) error {
	if m.SetEnableFunc != nil {
		return m.SetEnableFunc(ctx, name, enable)
	}
	return nil
}

func (m *MockServiceService) Start(ctx context.Context, name string) error {
	if m.StartFunc != nil {
		return m.StartFunc(ctx, name)
	}
	return nil
}

func (m *MockServiceService) Stop(ctx context.Context, name string) error {
	if m.StopFunc != nil {
		return m.StopFunc(ctx, name)
	}
	return nil
}

func (m *MockServiceService) Restart(ctx context.Context, name string) error {
	if m.RestartFunc != nil {
		return m.RestartFunc(ctx, name)
	}
	return nil
}

func (m *MockServiceService) Reload(ctx context.Context, name string) error {
	if m.ReloadFunc != nil {
		return m.ReloadFunc(ctx, name)
	}
	return nil
}
