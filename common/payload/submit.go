package payload

type SubmitRequest struct {
	Timestamp  int64             `json:"timestamp"`
	DeviceName string            `json:"device_name"`
	Brief      State             `json:"brief"`
	HashList   map[string]string `json:"hash_list"`
	UrlList    map[string]string `json:"url_list"`
}

type State struct {
	CPUTotal   int     `json:"cpu_total"`
	CPUPercent float64 `json:"cpu_percent"`

	MemoryTotal   uint64  `json:"memory_total"`
	MemoryPercent float64 `json:"memory_used"`

	DiskTotal uint64 `json:"disk_total"`
	DiskUsed  uint64 `json:"disk_used"`

	KernelVersion string `json:"kernel_version"`
	KernelArch    string `json:"kernel_arch"`

	Platform string `json:"platform"`
	PFamily  string `json:"platform_family"`
	PVersion string `json:"platform_version"`

	Hostname string `json:"hostname"`
}

type SubmitResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}
