package truenas

// NFSShareResponse represents an NFS share from the TrueNAS API.
type NFSShareResponse struct {
	ID              int64    `json:"id"`
	Path            string   `json:"path"`
	Aliases         []string `json:"aliases"`
	Comment         string   `json:"comment"`
	Networks        []string `json:"networks"`
	Hosts           []string `json:"hosts"`
	RO              bool     `json:"ro"`
	MaprootUser     *string  `json:"maproot_user"`
	MaprootGroup    *string  `json:"maproot_group"`
	MapallUser      *string  `json:"mapall_user"`
	MapallGroup     *string  `json:"mapall_group"`
	Security        []string `json:"security"`
	Enabled         bool     `json:"enabled"`
	Locked          *bool    `json:"locked"`
	ExposeSnapshots bool     `json:"expose_snapshots"`
}

// NFSConfigResponse represents the NFS service configuration from the TrueNAS API.
type NFSConfigResponse struct {
	ID              int64    `json:"id"`
	Servers         *int64   `json:"servers"`
	AllowNonroot    bool     `json:"allow_nonroot"`
	Protocols       []string `json:"protocols"`
	V4Krb           bool     `json:"v4_krb"`
	V4Domain        string   `json:"v4_domain"`
	Bindip          []string `json:"bindip"`
	MountdPort      *int64   `json:"mountd_port"`
	RpcstatdPort    *int64   `json:"rpcstatd_port"`
	RpclockdPort    *int64   `json:"rpclockd_port"`
	MountdLog       bool     `json:"mountd_log"`
	StatdLockdLog   bool     `json:"statd_lockd_log"`
	V4KrbEnabled    bool     `json:"v4_krb_enabled"`
	UserdManageGids bool     `json:"userd_manage_gids"`
	KeytabHasNFSSPN bool     `json:"keytab_has_nfs_spn"`
	ManagedNfsd     bool     `json:"managed_nfsd"`
	RDMA            bool     `json:"rdma"`
}
