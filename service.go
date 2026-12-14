package truenas

// ServiceResponse represents a system service from the TrueNAS API.
type ServiceResponse struct {
	ID      int64   `json:"id"`
	Service string  `json:"service"`
	Enable  bool    `json:"enable"`
	State   string  `json:"state"`
	Pids    []int64 `json:"pids"`
}
