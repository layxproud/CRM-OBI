package model

import "time"

type Device struct {
	JournalEntryID   int       `json:"journal_entry_id"`
	AccountingNumber string    `json:"accounting_number"`
	DeviceType       string    `json:"device_type"`
	SerialNumber     *string   `json:"serial_number,omitempty"`
	Status           string    `json:"status"`
	LastName         string    `json:"last_name"`
	DepartmentName   string    `json:"department_name"`
	RegisteredAt     time.Time `json:"registered_at"`
	Signed           bool      `json:"signed"`
	// МНИ
	MNIName            *string `json:"mni_name,omitempty"`
	OldInventoryNumber *string `json:"old_inventory_number,omitempty"`
	// ЗМНИ
	FactoryNumber *string `json:"factory_number,omitempty"`
	PIN           *int    `json:"pin,omitempty"`
	// Диск
	DiskType     *string `json:"disk_type,omitempty"`
	SecrecyLevel *string `json:"secrecy_level,omitempty"`
}

// Запрос на регистрацию

type RegisterDeviceRequest struct {
	JournalID    int     `json:"journal_id"`
	EmployeeID   int     `json:"employee_id"`
	SerialNumber *string `json:"serial_number,omitempty"`
	DeviceType   string  `json:"device_type"`

	// MNI
	Name               *string `json:"name,omitempty"`
	OldInventoryNumber *string `json:"old_inventory_number,omitempty"`

	// ZMNI
	FactoryNumber *string `json:"factory_number,omitempty"`
	PIN           *int    `json:"pin,omitempty"`
	Password      *string `json:"password,omitempty"`

	// DISK
	DiskType     *string `json:"disk_type,omitempty"`
	SecrecyLevel *string `json:"secrecy_level,omitempty"`
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

type UpdateEmployeeRequest struct {
	EmployeeID int `json:"employee_id"`
}

type RegisterResponse struct {
	DeviceID int `json:"device_id"`
}
