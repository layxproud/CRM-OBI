package model

type OrphanDevice struct {
	DeviceID     int     `json:"device_id"`
	DeviceType   string  `json:"device_type"`
	SerialNumber *string `json:"serial_number,omitempty"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"created_at"`
}
