package payload

type RegisterRequest struct {
	DeviceName string `json:"device_name"`
}

type RegisterResponse struct {
	DeviceName string `json:"device_name"`
	DeviceKey  string `json:"device_key"`
}