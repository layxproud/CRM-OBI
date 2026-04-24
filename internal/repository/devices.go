package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type DeviceRepository struct {
	db *sql.DB
}

func NewDeviceRepository(db *sql.DB) *DeviceRepository {
	return &DeviceRepository{db: db}
}

func (r *DeviceRepository) GetByAccountingNumber(ctx context.Context, number string) (*model.Device, error) {
	query := `
        SELECT 
            accounting_number,
            device_type,
            serial_number,
            status,
            last_name,
            department_name
        FROM v_devices
        WHERE accounting_number = $1
    `

	var d model.Device
	err := r.db.QueryRowContext(ctx, query, number).Scan(
		&d.AccountingNumber,
		&d.DeviceType,
		&d.SerialNumber,
		&d.Status,
		&d.LastName,
		&d.Department,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("query device: %w", err)
	}

	return &d, nil
}
