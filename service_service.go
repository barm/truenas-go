package truenas

import (
	"context"
	"encoding/json"
	"fmt"
)

// Service states reported by the API.
const (
	ServiceStateRunning = "RUNNING"
	ServiceStateStopped = "STOPPED"
)

// Service is the user-facing representation of a TrueNAS system service
// such as "nfs", "cifs" or "ssh".
type Service struct {
	ID int64
	// Name is the service name, e.g. "nfs".
	Name string
	// Enable reports whether the service starts on boot.
	Enable bool
	// State is the current state, e.g. ServiceStateRunning.
	State string
	Pids  []int64
}

// Running reports whether the service is currently running.
func (s Service) Running() bool {
	return s.State == ServiceStateRunning
}

// ServiceService provides typed methods for the service.* API namespace.
type ServiceService struct {
	client  AsyncCaller
	version Version
}

// NewServiceService creates a new ServiceService.
func NewServiceService(c AsyncCaller, v Version) *ServiceService {
	return &ServiceService{client: c, version: v}
}

// Get returns a service by name (e.g. "nfs"), or nil if not found.
func (s *ServiceService) Get(ctx context.Context, name string) (*Service, error) {
	filter := [][]any{{"service", "=", name}}
	result, err := s.client.Call(ctx, "service.query", filter)
	if err != nil {
		return nil, err
	}

	var responses []ServiceResponse
	if err := json.Unmarshal(result, &responses); err != nil {
		return nil, fmt.Errorf("parse query response: %w", err)
	}
	if len(responses) == 0 {
		return nil, nil
	}
	svc := serviceFromResponse(responses[0])
	return &svc, nil
}

// List returns all services.
func (s *ServiceService) List(ctx context.Context) ([]Service, error) {
	result, err := s.client.Call(ctx, "service.query", nil)
	if err != nil {
		return nil, err
	}

	var responses []ServiceResponse
	if err := json.Unmarshal(result, &responses); err != nil {
		return nil, fmt.Errorf("parse query response: %w", err)
	}

	services := make([]Service, len(responses))
	for i, resp := range responses {
		services[i] = serviceFromResponse(resp)
	}
	return services, nil
}

// SetEnable sets whether a service starts on boot. It does not start or stop
// the service.
func (s *ServiceService) SetEnable(ctx context.Context, name string, enable bool) error {
	_, err := s.client.Call(ctx, "service.update", []any{name, map[string]any{"enable": enable}})
	return err
}

// Start starts a service.
func (s *ServiceService) Start(ctx context.Context, name string) error {
	return s.control(ctx, "START", name)
}

// Stop stops a service.
func (s *ServiceService) Stop(ctx context.Context, name string) error {
	return s.control(ctx, "STOP", name)
}

// Restart restarts a service.
func (s *ServiceService) Restart(ctx context.Context, name string) error {
	return s.control(ctx, "RESTART", name)
}

// Reload reloads a service.
func (s *ServiceService) Reload(ctx context.Context, name string) error {
	return s.control(ctx, "RELOAD", name)
}

// control performs a start/stop/restart/reload. TrueNAS 25.10 added the
// service.control job and deprecated service.start and friends (removed in
// 27), so 25.10+ uses service.control and older versions the per-verb methods.
// Failures are raised rather than reported as false (silent=false).
func (s *ServiceService) control(ctx context.Context, verb, name string) error {
	options := map[string]any{"silent": false}

	var (
		result json.RawMessage
		err    error
	)
	if s.version.AtLeast(25, 10) {
		result, err = s.client.CallAndWait(ctx, "service.control", []any{verb, name, options})
	} else {
		result, err = s.client.Call(ctx, legacyServiceMethod(verb), []any{name, options})
	}
	if err != nil {
		return err
	}

	var ok bool
	if err := json.Unmarshal(result, &ok); err != nil {
		return fmt.Errorf("parse %s response: %w", verb, err)
	}
	if !ok {
		return fmt.Errorf("service %s: %s did not succeed", name, verb)
	}
	return nil
}

// legacyServiceMethod maps a service.control verb to its pre-25.10 method.
func legacyServiceMethod(verb string) string {
	switch verb {
	case "STOP":
		return "service.stop"
	case "RESTART":
		return "service.restart"
	case "RELOAD":
		return "service.reload"
	default:
		return "service.start"
	}
}

// serviceFromResponse converts a wire-format ServiceResponse to a user-facing Service.
func serviceFromResponse(resp ServiceResponse) Service {
	return Service{
		ID:     resp.ID,
		Name:   resp.Service,
		Enable: resp.Enable,
		State:  resp.State,
		Pids:   resp.Pids,
	}
}
