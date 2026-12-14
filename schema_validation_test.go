package truenas

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/deevus/truenas-go/api"
)

// These tests validate the parameter maps the service layer builds against the
// TrueNAS JSON Schema embedded in the api package. They catch a class of bug
// that mock-based tests cannot: params that are well-formed Go but rejected by
// the middleware, such as sending "" for a field the API declares non-empty or
// formats as an email address.

// compileArgSchema compiles the schema for one positional argument of a method.
// The embedded schemas use draft-7 (notably array-form "items"), and formats
// are asserted rather than annotated so "format": "email" is enforced.
func compileArgSchema(t *testing.T, method string, argIdx int) *jsonschema.Schema {
	t.Helper()

	version := api.LatestVersion()
	raw, err := api.ArgSchema(version, method, argIdx)
	if err != nil {
		t.Fatalf("loading schema for %s arg %d: %v", method, argIdx, err)
	}

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parsing schema for %s: %v", method, err)
	}

	url := "truenas://" + version + "/" + method
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft7)
	c.AssertFormat()
	if err := c.AddResource(url, doc); err != nil {
		t.Fatalf("adding schema resource for %s: %v", method, err)
	}
	schema, err := c.Compile(url)
	if err != nil {
		t.Fatalf("compiling schema for %s: %v", method, err)
	}
	return schema
}

// asJSONValue round-trips a params map through JSON so the validator sees the
// same types the wire does (int64 becomes a number, nil becomes null).
func asJSONValue(t *testing.T, params map[string]any) any {
	t.Helper()

	encoded, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshaling params: %v", err)
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
	if err != nil {
		t.Fatalf("decoding params: %v", err)
	}
	return value
}

func assertValid(t *testing.T, method string, argIdx int, params map[string]any) {
	t.Helper()

	if err := compileArgSchema(t, method, argIdx).Validate(asJSONValue(t, params)); err != nil {
		t.Errorf("params rejected by the %s schema:\n%v", method, err)
	}
}

func TestUserCreateParamsMatchSchema(t *testing.T) {
	tests := []struct {
		name string
		opts CreateUserOpts
	}{
		{
			name: "minimal",
			opts: CreateUserOpts{Username: "jdoe", FullName: "John Doe"},
		},
		{
			name: "existing primary group",
			opts: CreateUserOpts{Username: "jdoe", FullName: "John Doe", Password: "hunter2xyz", Group: 42},
		},
		{
			name: "all fields",
			opts: CreateUserOpts{
				Username: "jdoe", FullName: "John Doe", Email: "jdoe@example.com", UID: 3001,
				Password: "hunter2xyz", GroupCreate: true, Groups: []int64{100},
				Home: "/mnt/tank/home/jdoe", HomeCreate: true, HomeMode: "700",
				Shell: "/usr/bin/bash", SMB: true, SSHPasswordEnabled: true,
				SSHPubKey: "ssh-ed25519 AAAAC3Nz", SudoCommands: []string{"/usr/bin/apt"},
				SudoCommandsNopasswd: []string{"/usr/bin/systemctl"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertValid(t, "user.create", 0, userCreateOptsToParams(tt.opts))
		})
	}
}

func TestUserUpdateParamsMatchSchema(t *testing.T) {
	tests := []struct {
		name string
		opts UpdateUserOpts
	}{
		{
			name: "minimal",
			opts: UpdateUserOpts{Username: "jdoe", FullName: "John Doe"},
		},
		{
			name: "all fields",
			opts: UpdateUserOpts{
				Username: "jdoe", FullName: "John Doe", Email: StringPtr("jdoe@example.com"),
				Password: "hunter2xyz", Group: 42, Groups: []int64{100},
				Home: "/mnt/tank/home/jdoe", HomeMode: "700", Shell: "/usr/bin/bash",
				SMB: BoolPtr(true), SSHPasswordEnabled: BoolPtr(true), SSHPubKey: StringPtr("ssh-ed25519 AAAAC3Nz"),
				Locked: BoolPtr(true), SudoCommands: []string{}, SudoCommandsNopasswd: []string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertValid(t, "user.update", 1, userUpdateOptsToParams(tt.opts))
		})
	}
}

func TestGroupCreateParamsMatchSchema(t *testing.T) {
	tests := []struct {
		name string
		opts CreateGroupOpts
	}{
		{
			name: "minimal",
			opts: CreateGroupOpts{Name: "devs"},
		},
		{
			name: "all fields",
			opts: CreateGroupOpts{
				Name: "devs", GID: 5000, SMB: true,
				SudoCommands: []string{"/usr/bin/apt"}, SudoCommandsNopasswd: []string{"/usr/bin/systemctl"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertValid(t, "group.create", 0, groupCreateOptsToParams(tt.opts))
		})
	}
}

func TestGroupUpdateParamsMatchSchema(t *testing.T) {
	tests := []struct {
		name string
		opts UpdateGroupOpts
	}{
		{
			name: "minimal",
			opts: UpdateGroupOpts{Name: "devs"},
		},
		{
			name: "all fields",
			opts: UpdateGroupOpts{
				Name: "devs", SMB: BoolPtr(false),
				SudoCommands: []string{}, SudoCommandsNopasswd: []string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertValid(t, "group.update", 1, groupUpdateOptsToParams(tt.opts))
		})
	}
}

// TestEmptyStringParamsRejectedBySchema is a guard on the guard: it pins the
// reason optional string fields are omitted rather than sent empty. The API
// declares home and shell non-empty and email as an address or null, so the
// obvious "always send everything" shape is rejected.
func TestEmptyStringParamsRejectedBySchema(t *testing.T) {
	alwaysSendEverything := map[string]any{
		"username":             "jdoe",
		"full_name":            "John Doe",
		"email":                "",
		"password_disabled":    false,
		"home":                 "",
		"home_mode":            "",
		"shell":                "",
		"smb":                  false,
		"ssh_password_enabled": false,
		"locked":               false,
	}

	err := compileArgSchema(t, "user.create", 0).Validate(asJSONValue(t, alwaysSendEverything))
	if err == nil {
		t.Fatal("expected the schema to reject empty strings for email, home and shell")
	}

	for _, field := range []string{"email", "home", "shell"} {
		if !bytes.Contains([]byte(err.Error()), []byte(field)) {
			t.Errorf("expected %s to be reported as invalid, got:\n%v", field, err)
		}
	}
}

func TestNFSShareParamsMatchSchema(t *testing.T) {
	tests := []struct {
		name string
		opts CreateNFSShareOpts
	}{
		{name: "minimal", opts: CreateNFSShareOpts{Path: "/mnt/tank/share", Enabled: true}},
		{
			name: "all fields",
			opts: CreateNFSShareOpts{
				Path: "/mnt/tank/share", Comment: "Share", Networks: []string{"192.168.1.0/24"},
				Hosts: []string{"192.168.1.100"}, ReadOnly: true, MaprootUser: "root", MaprootGroup: "wheel",
				MapallUser: "brian", MapallGroup: "dialout", Security: []string{"SYS"}, Enabled: true,
			},
		},
	}

	svc := NewNFSService(nil, Version{Major: 25, Minor: 4})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := svc.shareOptsToParams(tt.opts)
			assertValid(t, "sharing.nfs.create", 0, params)
			assertValid(t, "sharing.nfs.update", 1, params)
		})
	}
}

func TestNFSConfigParamsMatchSchema(t *testing.T) {
	tests := []struct {
		name string
		opts UpdateNFSConfigOpts
	}{
		{name: "empty", opts: UpdateNFSConfigOpts{}},
		{
			name: "all fields",
			opts: UpdateNFSConfigOpts{
				Servers: Int64Ptr(0), AllowNonroot: BoolPtr(true), Protocols: []string{"NFSV3", "NFSV4"},
				V4Krb: BoolPtr(false), V4Domain: StringPtr(""), Bindip: []string{},
				MountdPort: Int64Ptr(618), RpcstatdPort: Int64Ptr(0), RpclockdPort: Int64Ptr(0),
				MountdLog: BoolPtr(false), StatdLockdLog: BoolPtr(false), UserdManageGids: BoolPtr(false),
				RDMA: BoolPtr(false),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertValid(t, "nfs.update", 0, nfsConfigOptsToParams(tt.opts))
		})
	}
}

func TestSnapshotTaskParamsMatchSchema(t *testing.T) {
	tests := []struct {
		name string
		opts CreateSnapshotTaskOpts
	}{
		{
			name: "minimal",
			opts: CreateSnapshotTaskOpts{
				Dataset:  "tank/data",
				Schedule: SnapshotTaskSchedule{Minute: "0", Hour: "*", Dom: "*", Month: "*", Dow: "*"},
			},
		},
		{
			name: "all fields",
			opts: CreateSnapshotTaskOpts{
				Dataset: "tank/data", Recursive: true, LifetimeValue: 30, LifetimeUnit: "DAY", Enabled: true,
				Exclude: []string{"tank/data/tmp"}, NamingSchema: "auto-%Y-%m-%d_%H-%M", AllowEmpty: false,
				Schedule: SnapshotTaskSchedule{Minute: "0", Hour: "0", Dom: "*", Month: "*", Dow: "*", Begin: "00:00", End: "23:59"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := snapshotTaskOptsToParams(tt.opts)
			assertValid(t, "pool.snapshottask.create", 0, params)
			params["fixate_removal_date"] = true
			assertValid(t, "pool.snapshottask.update", 1, params)
		})
	}
}
