package truenas

import "encoding/json"

// SnapshotTaskResponse represents a periodic snapshot task from the TrueNAS API.
type SnapshotTaskResponse struct {
	ID            int64                        `json:"id"`
	Dataset       string                       `json:"dataset"`
	Recursive     bool                         `json:"recursive"`
	LifetimeValue int64                        `json:"lifetime_value"`
	LifetimeUnit  string                       `json:"lifetime_unit"`
	Enabled       bool                         `json:"enabled"`
	Exclude       []string                     `json:"exclude"`
	NamingSchema  string                       `json:"naming_schema"`
	AllowEmpty    bool                         `json:"allow_empty"`
	Schedule      SnapshotTaskScheduleResponse `json:"schedule"`
	VMwareSync    bool                         `json:"vmware_sync"`
	// State is free-form status information (e.g. {"state": "FINISHED"}).
	State json.RawMessage `json:"state"`
}

// SnapshotTaskScheduleResponse is the cron schedule of a periodic snapshot
// task. Begin and End ("HH:MM") bound the window in which snapshots are taken.
type SnapshotTaskScheduleResponse struct {
	Minute string `json:"minute"`
	Hour   string `json:"hour"`
	Dom    string `json:"dom"`
	Month  string `json:"month"`
	Dow    string `json:"dow"`
	Begin  string `json:"begin"`
	End    string `json:"end"`
}
