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
	var d model.Device
	err := r.db.QueryRowContext(ctx, `
        SELECT 
            accounting_number, device_type, serial_number,
            status, last_name, department_name
        FROM v_devices
        WHERE accounting_number = $1`, number,
	).Scan(&d.AccountingNumber, &d.DeviceType, &d.SerialNumber,
		&d.Status, &d.LastName, &d.DepartmentName)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("GetByAccountingNumber: %w", err)
	}
	return &d, nil
}

func (r *DeviceRepository) SearchByLastName(ctx context.Context, lastName string) ([]model.Device, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT 	accounting_number, device_type, serial_number,
				status, last_name, department_name
        FROM v_active_devices
        WHERE last_name ILIKE $1
		ORDER BY last_name, accounting_number`, "%"+lastName+"%")
	if err != nil {
		return nil, fmt.Errorf("SearchByLastName: %w", err)
	}
	defer rows.Close()
	return scanDevices(rows)
}

func (r *DeviceRepository) SearchByDepartment(ctx context.Context, deptID int) ([]model.Device, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT 	accounting_number, device_type, serial_number,
				status, last_name, department_name
        FROM v_active_devices
        WHERE department_id = $1
		ORDER BY last_name, accounting_number`, deptID)
	if err != nil {
		return nil, fmt.Errorf("SearchByDepartment: %w", err)
	}
	defer rows.Close()
	return scanDevices(rows)
}

func scanDevices(rows *sql.Rows) ([]model.Device, error) {
	var result []model.Device
	for rows.Next() {
		var d model.Device
		if err := rows.Scan(
			&d.AccountingNumber, &d.DeviceType, &d.SerialNumber,
			&d.Status, &d.LastName, &d.DepartmentName,
		); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		result = append(result, d)
	}
	return result, rows.Err()
}
