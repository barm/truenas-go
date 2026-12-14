package truenas

import (
	"context"
	"encoding/json"
	"fmt"
)

// NFSShare is the user-facing representation of a TrueNAS NFS share.
// Empty map fields mean "no mapping" (the API's null).
type NFSShare struct {
	ID              int64
	Path            string
	Comment         string
	Networks        []string
	Hosts           []string
	ReadOnly        bool
	MaprootUser     string
	MaprootGroup    string
	MapallUser      string
	MapallGroup     string
	Security        []string
	Enabled         bool
	ExposeSnapshots bool
	// Locked reports whether the share is on a locked dataset. Nil when the
	// API did not report lock status.
	Locked *bool
}

// CreateNFSShareOpts contains options for creating an NFS share.
// Empty map fields are sent as null (no mapping).
type CreateNFSShareOpts struct {
	Path            string
	Comment         string
	Networks        []string
	Hosts           []string
	ReadOnly        bool
	MaprootUser     string
	MaprootGroup    string
	MapallUser      string
	MapallGroup     string
	Security        []string
	Enabled         bool
	ExposeSnapshots bool
}

// UpdateNFSShareOpts contains options for updating an NFS share.
// All fields are always sent on update.
type UpdateNFSShareOpts = CreateNFSShareOpts

// NFSConfig is the user-facing representation of the NFS service configuration.
// Servers and the port fields use 0 for "unset" (the API's null): the server
// then picks the number of nfsd threads or the port itself.
type NFSConfig struct {
	Servers         int64
	AllowNonroot    bool
	Protocols       []string
	V4Krb           bool
	V4Domain        string
	Bindip          []string
	MountdPort      int64
	RpcstatdPort    int64
	RpclockdPort    int64
	MountdLog       bool
	StatdLockdLog   bool
	UserdManageGids bool
	RDMA            bool
	// Read-only status fields.
	V4KrbEnabled    bool
	KeytabHasNFSSPN bool
	ManagedNfsd     bool
}

// UpdateNFSConfigOpts contains options for updating the NFS service
// configuration. Nil fields are left unchanged. For Servers and the port
// fields, a pointer to 0 resets the value to null (server-managed).
type UpdateNFSConfigOpts struct {
	Servers         *int64
	AllowNonroot    *bool
	Protocols       []string
	V4Krb           *bool
	V4Domain        *string
	Bindip          []string
	MountdPort      *int64
	RpcstatdPort    *int64
	RpclockdPort    *int64
	MountdLog       *bool
	StatdLockdLog   *bool
	UserdManageGids *bool
	RDMA            *bool
}

// NFSService provides typed methods for the sharing.nfs.* and nfs.* API namespaces.
type NFSService struct {
	client  Caller
	version Version
}

// NewNFSService creates a new NFSService.
func NewNFSService(c Caller, v Version) *NFSService {
	return &NFSService{client: c, version: v}
}

// CreateShare creates an NFS share and returns the full object.
func (s *NFSService) CreateShare(ctx context.Context, opts CreateNFSShareOpts) (*NFSShare, error) {
	result, err := s.client.Call(ctx, "sharing.nfs.create", s.shareOptsToParams(opts))
	if err != nil {
		return nil, err
	}
	return parseNFSShare(result, "create")
}

// GetShare returns an NFS share by ID, or nil if not found.
func (s *NFSService) GetShare(ctx context.Context, id int64) (*NFSShare, error) {
	result, err := s.client.Call(ctx, "sharing.nfs.get_instance", id)
	if err != nil {
		if isNotFoundError(err) {
			return nil, nil
		}
		return nil, err
	}
	return parseNFSShare(result, "get_instance")
}

// ListShares returns all NFS shares.
func (s *NFSService) ListShares(ctx context.Context) ([]NFSShare, error) {
	result, err := s.client.Call(ctx, "sharing.nfs.query", nil)
	if err != nil {
		return nil, err
	}

	var responses []NFSShareResponse
	if err := json.Unmarshal(result, &responses); err != nil {
		return nil, fmt.Errorf("parse query response: %w", err)
	}

	shares := make([]NFSShare, len(responses))
	for i, resp := range responses {
		shares[i] = nfsShareFromResponse(resp)
	}
	return shares, nil
}

// UpdateShare updates an NFS share and returns the full object.
func (s *NFSService) UpdateShare(ctx context.Context, id int64, opts UpdateNFSShareOpts) (*NFSShare, error) {
	result, err := s.client.Call(ctx, "sharing.nfs.update", []any{id, s.shareOptsToParams(opts)})
	if err != nil {
		return nil, err
	}
	return parseNFSShare(result, "update")
}

// DeleteShare deletes an NFS share by ID.
func (s *NFSService) DeleteShare(ctx context.Context, id int64) error {
	_, err := s.client.Call(ctx, "sharing.nfs.delete", id)
	return err
}

// GetConfig returns the NFS service configuration.
func (s *NFSService) GetConfig(ctx context.Context) (*NFSConfig, error) {
	result, err := s.client.Call(ctx, "nfs.config", nil)
	if err != nil {
		return nil, err
	}
	return parseNFSConfig(result, "config")
}

// UpdateConfig updates the NFS service configuration and returns the result.
func (s *NFSService) UpdateConfig(ctx context.Context, opts UpdateNFSConfigOpts) (*NFSConfig, error) {
	result, err := s.client.Call(ctx, "nfs.update", nfsConfigOptsToParams(opts))
	if err != nil {
		return nil, err
	}
	return parseNFSConfig(result, "update")
}

func parseNFSShare(result json.RawMessage, op string) (*NFSShare, error) {
	var resp NFSShareResponse
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("parse %s response: %w", op, err)
	}
	share := nfsShareFromResponse(resp)
	return &share, nil
}

func parseNFSConfig(result json.RawMessage, op string) (*NFSConfig, error) {
	var resp NFSConfigResponse
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("parse %s response: %w", op, err)
	}
	cfg := nfsConfigFromResponse(resp)
	return &cfg, nil
}

// nullableString maps "" to null, as the API types the map fields string|null.
func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// nonNilStrings returns an empty slice for nil so the API receives [] not null.
func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// shareOptsToParams converts CreateNFSShareOpts to API parameters.
// expose_snapshots exists from 25.04; it is sent when set, or always on
// 25.04+ so that it can be turned off again.
func (s *NFSService) shareOptsToParams(opts CreateNFSShareOpts) map[string]any {
	params := map[string]any{
		"path":          opts.Path,
		"comment":       opts.Comment,
		"networks":      nonNilStrings(opts.Networks),
		"hosts":         nonNilStrings(opts.Hosts),
		"ro":            opts.ReadOnly,
		"maproot_user":  nullableString(opts.MaprootUser),
		"maproot_group": nullableString(opts.MaprootGroup),
		"mapall_user":   nullableString(opts.MapallUser),
		"mapall_group":  nullableString(opts.MapallGroup),
		"security":      nonNilStrings(opts.Security),
		"enabled":       opts.Enabled,
	}
	if opts.ExposeSnapshots || s.version.AtLeast(25, 4) {
		params["expose_snapshots"] = opts.ExposeSnapshots
	}
	return params
}

// nullableInt maps 0 to null for the API's optional integer fields.
func nullableInt(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

// nfsConfigOptsToParams converts UpdateNFSConfigOpts to API parameters,
// sending only the fields that are set.
func nfsConfigOptsToParams(opts UpdateNFSConfigOpts) map[string]any {
	params := map[string]any{}
	if opts.Servers != nil {
		params["servers"] = nullableInt(*opts.Servers)
	}
	if opts.AllowNonroot != nil {
		params["allow_nonroot"] = *opts.AllowNonroot
	}
	if opts.Protocols != nil {
		params["protocols"] = opts.Protocols
	}
	if opts.V4Krb != nil {
		params["v4_krb"] = *opts.V4Krb
	}
	if opts.V4Domain != nil {
		params["v4_domain"] = *opts.V4Domain
	}
	if opts.Bindip != nil {
		params["bindip"] = opts.Bindip
	}
	if opts.MountdPort != nil {
		params["mountd_port"] = nullableInt(*opts.MountdPort)
	}
	if opts.RpcstatdPort != nil {
		params["rpcstatd_port"] = nullableInt(*opts.RpcstatdPort)
	}
	if opts.RpclockdPort != nil {
		params["rpclockd_port"] = nullableInt(*opts.RpclockdPort)
	}
	if opts.MountdLog != nil {
		params["mountd_log"] = *opts.MountdLog
	}
	if opts.StatdLockdLog != nil {
		params["statd_lockd_log"] = *opts.StatdLockdLog
	}
	if opts.UserdManageGids != nil {
		params["userd_manage_gids"] = *opts.UserdManageGids
	}
	if opts.RDMA != nil {
		params["rdma"] = *opts.RDMA
	}
	return params
}

// nfsShareFromResponse converts a wire-format NFSShareResponse to a user-facing NFSShare.
func nfsShareFromResponse(resp NFSShareResponse) NFSShare {
	return NFSShare{
		ID:              resp.ID,
		Path:            resp.Path,
		Comment:         resp.Comment,
		Networks:        nonNilStrings(resp.Networks),
		Hosts:           nonNilStrings(resp.Hosts),
		ReadOnly:        resp.RO,
		MaprootUser:     derefString(resp.MaprootUser),
		MaprootGroup:    derefString(resp.MaprootGroup),
		MapallUser:      derefString(resp.MapallUser),
		MapallGroup:     derefString(resp.MapallGroup),
		Security:        nonNilStrings(resp.Security),
		Enabled:         resp.Enabled,
		ExposeSnapshots: resp.ExposeSnapshots,
		Locked:          resp.Locked,
	}
}

// nfsConfigFromResponse converts a wire-format NFSConfigResponse to a user-facing NFSConfig.
func nfsConfigFromResponse(resp NFSConfigResponse) NFSConfig {
	return NFSConfig{
		Servers:         derefInt64(resp.Servers),
		AllowNonroot:    resp.AllowNonroot,
		Protocols:       nonNilStrings(resp.Protocols),
		V4Krb:           resp.V4Krb,
		V4Domain:        resp.V4Domain,
		Bindip:          nonNilStrings(resp.Bindip),
		MountdPort:      derefInt64(resp.MountdPort),
		RpcstatdPort:    derefInt64(resp.RpcstatdPort),
		RpclockdPort:    derefInt64(resp.RpclockdPort),
		MountdLog:       resp.MountdLog,
		StatdLockdLog:   resp.StatdLockdLog,
		UserdManageGids: resp.UserdManageGids,
		RDMA:            resp.RDMA,
		V4KrbEnabled:    resp.V4KrbEnabled,
		KeytabHasNFSSPN: resp.KeytabHasNFSSPN,
		ManagedNfsd:     resp.ManagedNfsd,
	}
}
