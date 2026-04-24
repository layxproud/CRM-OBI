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

// Запросы на регистрацию

type RegisterMNIRequest struct {
	JournalID          int     `json:"journal_id"`
	EntryNumber        int     `json:"entry_number"`
	EmployeeID         int     `json:"employee_id"`
	SerialNumber       *string `json:"serial_number"`
	Name               string  `json:"name"`
	OldInventoryNumber *string `json:"old_inventory_number"`
}

type RegisterZMNIRequest struct {
	JournalID     int     `json:"journal_id"`
	EntryNumber   int     `json:"entry_number"`
	EmployeeID    int     `json:"employee_id"`
	SerialNumber  *string `json:"serial_number"`
	FactoryNumber *string `json:"factory_number"`
	PIN           *int    `json:"pin"`
	Password      *string `json:"password"`
}

type RegisterDiskRequest struct {
	JournalID    int     `json:"journal_id"`
	EntryNumber  int     `json:"entry_number"`
	EmployeeID   int     `json:"employee_id"`
	SerialNumber *string `json:"serial_number"`
	DiskType     string  `json:"disk_type"`
	SecrecyLevel *string `json:"secrecy_level"`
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
