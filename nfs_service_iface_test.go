package truenas

import (
	"context"
	"errors"
	"testing"
)

func TestMockNFSService_ImplementsInterface(t *testing.T) {
	var _ NFSServiceAPI = (*NFSService)(nil)
	var _ NFSServiceAPI = (*MockNFSService)(nil)
}

func TestMockNFSService_DefaultsToNil(t *testing.T) {
	mock := &MockNFSService{}
	ctx := context.Background()

	if share, err := mock.CreateShare(ctx, CreateNFSShareOpts{}); share != nil || err != nil {
		t.Errorf("CreateShare: expected nil, nil; got %v, %v", share, err)
	}
	if share, err := mock.GetShare(ctx, 1); share != nil || err != nil {
		t.Errorf("GetShare: expected nil, nil; got %v, %v", share, err)
	}
	if shares, err := mock.ListShares(ctx); shares != nil || err != nil {
		t.Errorf("ListShares: expected nil, nil; got %v, %v", shares, err)
	}
	if share, err := mock.UpdateShare(ctx, 1, UpdateNFSShareOpts{}); share != nil || err != nil {
		t.Errorf("UpdateShare: expected nil, nil; got %v, %v", share, err)
	}
	if err := mock.DeleteShare(ctx, 1); err != nil {
		t.Errorf("DeleteShare: expected nil, got %v", err)
	}
	if cfg, err := mock.GetConfig(ctx); cfg != nil || err != nil {
		t.Errorf("GetConfig: expected nil, nil; got %v, %v", cfg, err)
	}
	if cfg, err := mock.UpdateConfig(ctx, UpdateNFSConfigOpts{}); cfg != nil || err != nil {
		t.Errorf("UpdateConfig: expected nil, nil; got %v, %v", cfg, err)
	}
}

func TestMockNFSService_CallsFuncs(t *testing.T) {
	errSentinel := errors.New("sentinel")
	calls := 0
	mock := &MockNFSService{
		CreateShareFunc: func(ctx context.Context, opts CreateNFSShareOpts) (*NFSShare, error) {
			calls++
			return &NFSShare{Path: opts.Path}, nil
		},
		GetShareFunc: func(ctx context.Context, id int64) (*NFSShare, error) {
			calls++
			return &NFSShare{ID: id}, nil
		},
		ListSharesFunc: func(ctx context.Context) ([]NFSShare, error) {
			calls++
			return []NFSShare{{ID: 1}}, nil
		},
		UpdateShareFunc: func(ctx context.Context, id int64, opts UpdateNFSShareOpts) (*NFSShare, error) {
			calls++
			return &NFSShare{ID: id, Path: opts.Path}, nil
		},
		DeleteShareFunc: func(ctx context.Context, id int64) error {
			calls++
			return errSentinel
		},
		GetConfigFunc: func(ctx context.Context) (*NFSConfig, error) {
			calls++
			return &NFSConfig{AllowNonroot: true}, nil
		},
		UpdateConfigFunc: func(ctx context.Context, opts UpdateNFSConfigOpts) (*NFSConfig, error) {
			calls++
			return &NFSConfig{Protocols: opts.Protocols}, nil
		},
	}
	ctx := context.Background()

	if s, _ := mock.CreateShare(ctx, CreateNFSShareOpts{Path: "/mnt/a"}); s.Path != "/mnt/a" {
		t.Errorf("CreateShare: got %v", s)
	}
	if s, _ := mock.GetShare(ctx, 7); s.ID != 7 {
		t.Errorf("GetShare: got %v", s)
	}
	if s, _ := mock.ListShares(ctx); len(s) != 1 {
		t.Errorf("ListShares: got %v", s)
	}
	if s, _ := mock.UpdateShare(ctx, 3, UpdateNFSShareOpts{Path: "/mnt/b"}); s.ID != 3 || s.Path != "/mnt/b" {
		t.Errorf("UpdateShare: got %v", s)
	}
	if err := mock.DeleteShare(ctx, 3); !errors.Is(err, errSentinel) {
		t.Errorf("DeleteShare: got %v", err)
	}
	if c, _ := mock.GetConfig(ctx); !c.AllowNonroot {
		t.Errorf("GetConfig: got %v", c)
	}
	if c, _ := mock.UpdateConfig(ctx, UpdateNFSConfigOpts{Protocols: []string{"NFSV4"}}); len(c.Protocols) != 1 {
		t.Errorf("UpdateConfig: got %v", c)
	}
	if calls != 7 {
		t.Errorf("expected 7 calls, got %d", calls)
	}
}
