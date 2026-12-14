package truenas

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

func sampleNFSShareJSON() json.RawMessage {
	return json.RawMessage(`{
		"id": 3,
		"path": "/mnt/nas/photos",
		"aliases": [],
		"comment": "Photos",
		"networks": ["192.168.1.0/24"],
		"hosts": [],
		"ro": true,
		"maproot_user": null,
		"maproot_group": null,
		"mapall_user": "brian",
		"mapall_group": "dialout",
		"security": [],
		"enabled": true,
		"locked": false,
		"expose_snapshots": false
	}`)
}

func sampleNFSConfigJSON() json.RawMessage {
	return json.RawMessage(`{
		"id": 1,
		"servers": null,
		"allow_nonroot": true,
		"protocols": ["NFSV3", "NFSV4"],
		"v4_krb": false,
		"v4_domain": "",
		"bindip": [],
		"mountd_port": 618,
		"rpcstatd_port": null,
		"rpclockd_port": null,
		"mountd_log": false,
		"statd_lockd_log": false,
		"v4_krb_enabled": false,
		"userd_manage_gids": false,
		"keytab_has_nfs_spn": false,
		"managed_nfsd": true,
		"rdma": false
	}`)
}

func TestNFSService_CreateShare(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "sharing.nfs.create" {
				t.Errorf("expected sharing.nfs.create, got %s", method)
			}
			p := params.(map[string]any)
			if p["path"] != "/mnt/nas/photos" || p["ro"] != true || p["enabled"] != true {
				t.Errorf("unexpected params: %v", p)
			}
			if p["maproot_user"] != nil || p["maproot_group"] != nil {
				t.Errorf("expected empty maproot fields as null, got %v / %v", p["maproot_user"], p["maproot_group"])
			}
			if p["mapall_user"] != "brian" || p["mapall_group"] != "dialout" {
				t.Errorf("unexpected mapall: %v / %v", p["mapall_user"], p["mapall_group"])
			}
			if !reflect.DeepEqual(p["hosts"], []string{}) || !reflect.DeepEqual(p["security"], []string{}) {
				t.Errorf("expected nil lists as [], got hosts=%v security=%v", p["hosts"], p["security"])
			}
			if _, ok := p["expose_snapshots"]; ok {
				t.Error("expected expose_snapshots omitted on undetected version when false")
			}
			return sampleNFSShareJSON(), nil
		},
	}

	svc := NewNFSService(mock, Version{})
	share, err := svc.CreateShare(context.Background(), CreateNFSShareOpts{
		Path:        "/mnt/nas/photos",
		Comment:     "Photos",
		Networks:    []string{"192.168.1.0/24"},
		ReadOnly:    true,
		MapallUser:  "brian",
		MapallGroup: "dialout",
		Enabled:     true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := &NFSShare{
		ID: 3, Path: "/mnt/nas/photos", Comment: "Photos",
		Networks: []string{"192.168.1.0/24"}, Hosts: []string{}, ReadOnly: true,
		MapallUser: "brian", MapallGroup: "dialout", Security: []string{}, Enabled: true,
		Locked: BoolPtr(false),
	}
	if !reflect.DeepEqual(share, want) {
		t.Errorf("expected %+v, got %+v", want, share)
	}
}

func TestNFSService_CreateShare_ExposeSnapshotsByVersion(t *testing.T) {
	tests := []struct {
		name    string
		version Version
		expose  bool
		want    any
		present bool
	}{
		{"old version false omitted", Version{Major: 24, Minor: 10}, false, nil, false},
		{"old version true sent", Version{Major: 24, Minor: 10}, true, true, true},
		{"25.04 false sent", Version{Major: 25, Minor: 4}, false, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockCaller{
				callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
					v, ok := params.(map[string]any)["expose_snapshots"]
					if ok != tt.present || (ok && v != tt.want) {
						t.Errorf("expose_snapshots: present=%v value=%v", ok, v)
					}
					return sampleNFSShareJSON(), nil
				},
			}
			svc := NewNFSService(mock, tt.version)
			if _, err := svc.CreateShare(context.Background(), CreateNFSShareOpts{Path: "/mnt/a", ExposeSnapshots: tt.expose}); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestNFSService_CreateShare_Errors(t *testing.T) {
	svc := NewNFSService(&mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
	}, Version{})
	if _, err := svc.CreateShare(context.Background(), CreateNFSShareOpts{}); err == nil {
		t.Error("expected call error")
	}

	svc = NewNFSService(&mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return json.RawMessage(`not json`), nil
		},
	}, Version{})
	if _, err := svc.CreateShare(context.Background(), CreateNFSShareOpts{}); err == nil {
		t.Error("expected parse error")
	}
}

func TestNFSService_GetShare(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "sharing.nfs.get_instance" {
				t.Errorf("expected sharing.nfs.get_instance, got %s", method)
			}
			if params != int64(3) {
				t.Errorf("expected id 3, got %v", params)
			}
			return sampleNFSShareJSON(), nil
		},
	}
	share, err := NewNFSService(mock, Version{}).GetShare(context.Background(), 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if share.ID != 3 || share.MaprootUser != "" || !share.ReadOnly {
		t.Errorf("unexpected share: %+v", share)
	}
}

func TestNFSService_GetShare_NotFound(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("[ENOENT] None: NFS share 9 does not exist")
		},
	}
	share, err := NewNFSService(mock, Version{}).GetShare(context.Background(), 9)
	if err != nil || share != nil {
		t.Errorf("expected nil, nil; got %v, %v", share, err)
	}
}

func TestNFSService_GetShare_Error(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("connection refused")
		},
	}
	if _, err := NewNFSService(mock, Version{}).GetShare(context.Background(), 9); err == nil {
		t.Error("expected error")
	}
}

func TestNFSService_ListShares(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "sharing.nfs.query" {
				t.Errorf("expected sharing.nfs.query, got %s", method)
			}
			return json.RawMessage(`[` + string(sampleNFSShareJSON()) + `, {"id": 4, "path": "/mnt/nas/dvr", "enabled": true}]`), nil
		},
	}
	shares, err := NewNFSService(mock, Version{}).ListShares(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(shares) != 2 || shares[1].Path != "/mnt/nas/dvr" {
		t.Fatalf("unexpected shares: %+v", shares)
	}
	if shares[1].Networks == nil || shares[1].Locked != nil {
		t.Errorf("expected missing lists as [] and missing locked as nil: %+v", shares[1])
	}
}

func TestNFSService_ListShares_Errors(t *testing.T) {
	for name, fn := range map[string]func(ctx context.Context, method string, params any) (json.RawMessage, error){
		"call": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
		"parse": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return json.RawMessage(`{}`), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewNFSService(&mockCaller{callFunc: fn}, Version{}).ListShares(context.Background()); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestNFSService_UpdateShare(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "sharing.nfs.update" {
				t.Errorf("expected sharing.nfs.update, got %s", method)
			}
			args := params.([]any)
			if args[0] != int64(3) {
				t.Errorf("expected id 3, got %v", args[0])
			}
			p := args[1].(map[string]any)
			if p["ro"] != false || p["comment"] != "" {
				t.Errorf("expected full params with zero values, got %v", p)
			}
			return sampleNFSShareJSON(), nil
		},
	}
	share, err := NewNFSService(mock, Version{}).UpdateShare(context.Background(), 3, UpdateNFSShareOpts{Path: "/mnt/nas/photos"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if share.ID != 3 {
		t.Errorf("unexpected share: %+v", share)
	}
}

func TestNFSService_UpdateShare_Error(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
	}
	if _, err := NewNFSService(mock, Version{}).UpdateShare(context.Background(), 3, UpdateNFSShareOpts{}); err == nil {
		t.Error("expected error")
	}
}

func TestNFSService_DeleteShare(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "sharing.nfs.delete" || params != int64(3) {
				t.Errorf("unexpected call %s %v", method, params)
			}
			return json.RawMessage(`true`), nil
		},
	}
	if err := NewNFSService(mock, Version{}).DeleteShare(context.Background(), 3); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNFSService_GetConfig(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "nfs.config" || params != nil {
				t.Errorf("unexpected call %s %v", method, params)
			}
			return sampleNFSConfigJSON(), nil
		},
	}
	cfg, err := NewNFSService(mock, Version{}).GetConfig(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := &NFSConfig{
		AllowNonroot: true, Protocols: []string{"NFSV3", "NFSV4"}, Bindip: []string{},
		MountdPort: 618, ManagedNfsd: true,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("expected %+v, got %+v", want, cfg)
	}
}

func TestNFSService_GetConfig_Errors(t *testing.T) {
	for name, fn := range map[string]func(ctx context.Context, method string, params any) (json.RawMessage, error){
		"call": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
		"parse": func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return json.RawMessage(`[]`), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewNFSService(&mockCaller{callFunc: fn}, Version{}).GetConfig(context.Background()); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestNFSService_UpdateConfig(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			if method != "nfs.update" {
				t.Errorf("expected nfs.update, got %s", method)
			}
			p := params.(map[string]any)
			want := map[string]any{
				"allow_nonroot": true,
				"protocols":     []string{"NFSV3", "NFSV4"},
				"servers":       nil,
				"mountd_port":   int64(618),
			}
			if !reflect.DeepEqual(p, want) {
				t.Errorf("expected %v, got %v", want, p)
			}
			return sampleNFSConfigJSON(), nil
		},
	}
	cfg, err := NewNFSService(mock, Version{}).UpdateConfig(context.Background(), UpdateNFSConfigOpts{
		AllowNonroot: BoolPtr(true),
		Protocols:    []string{"NFSV3", "NFSV4"},
		Servers:      Int64Ptr(0),
		MountdPort:   Int64Ptr(618),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.AllowNonroot {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestNFSService_UpdateConfig_Error(t *testing.T) {
	mock := &mockCaller{
		callFunc: func(ctx context.Context, method string, params any) (json.RawMessage, error) {
			return nil, errors.New("boom")
		},
	}
	if _, err := NewNFSService(mock, Version{}).UpdateConfig(context.Background(), UpdateNFSConfigOpts{}); err == nil {
		t.Error("expected error")
	}
}

func TestNFSConfigOptsToParams_AllFields(t *testing.T) {
	params := nfsConfigOptsToParams(UpdateNFSConfigOpts{
		Servers:         Int64Ptr(8),
		AllowNonroot:    BoolPtr(false),
		Protocols:       []string{"NFSV4"},
		V4Krb:           BoolPtr(false),
		V4Domain:        StringPtr("example.com"),
		Bindip:          []string{"192.168.1.180"},
		MountdPort:      Int64Ptr(618),
		RpcstatdPort:    Int64Ptr(871),
		RpclockdPort:    Int64Ptr(0),
		MountdLog:       BoolPtr(true),
		StatdLockdLog:   BoolPtr(true),
		UserdManageGids: BoolPtr(true),
		RDMA:            BoolPtr(false),
	})
	want := map[string]any{
		"servers": int64(8), "allow_nonroot": false, "protocols": []string{"NFSV4"},
		"v4_krb": false, "v4_domain": "example.com", "bindip": []string{"192.168.1.180"},
		"mountd_port": int64(618), "rpcstatd_port": int64(871), "rpclockd_port": nil,
		"mountd_log": true, "statd_lockd_log": true, "userd_manage_gids": true, "rdma": false,
	}
	if !reflect.DeepEqual(params, want) {
		t.Errorf("expected %v, got %v", want, params)
	}

	if empty := nfsConfigOptsToParams(UpdateNFSConfigOpts{}); len(empty) != 0 {
		t.Errorf("expected no params for empty opts, got %v", empty)
	}
}
