package payload

type QueryRequest struct {
	DeviceName string `json:"device_name"`
}

type QueryResponse struct {
	DeviceName string   `json:"device_name"`
	Brief      bool     `json:"brief"`
	Files      []string `json:"files"`
	Sources    []string `json:"sources"`
}
