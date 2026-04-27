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

func (r *DeviceRepository) SearchByAccountingNumber(ctx context.Context, number string) (*model.Device, error) {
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
		return nil, fmt.Errorf("SearchByAccountingNumber: %w", err)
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

func (r *DeviceRepository) RegisterMNI(ctx context.Context, req *model.RegisterDeviceRequest) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var deviceID int

	err = tx.QueryRowContext(ctx,
		`INSERT INTO devices (device_type, serial_number)
		VALUES ('MNI', $1)
		RETURNING id`,
		req.SerialNumber,
	).Scan(&deviceID)
	if err != nil {
		return 0, fmt.Errorf("insert device: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO mni_devices (device_id, name, old_inventory_number)
		VALUES ($1, $2, $3)`,
		deviceID,
		req.Name,
		req.OldInventoryNumber,
	)
	if err != nil {
		return 0, fmt.Errorf("insert mni_devices: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id)
		VALUES (
			$1, 
			COALESCE((SELECT MAX(entry_number) FROM journal_entries WHERE journal_id = $1), 0) + 1, 
			$2, 
			$3
		)`,
		req.JournalID, deviceID, req.EmployeeID)
	if err != nil {
		return 0, fmt.Errorf("insert journal_entry: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return deviceID, nil
}

func (r *DeviceRepository) RegisterZMNI(ctx context.Context, req *model.RegisterDeviceRequest) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var deviceID int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO devices (device_type, serial_number)
		VALUES ('ZMNI', $1) 
		RETURNING id`,
		req.SerialNumber,
	).Scan(&deviceID)
	if err != nil {
		return 0, fmt.Errorf("insert device: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO zmni_devices (device_id, factory_number, pin, password)
		VALUES ($1, $2, $3, $4)`,
		deviceID,
		req.FactoryNumber,
		req.PIN,
		req.Password,
	)
	if err != nil {
		return 0, fmt.Errorf("insert zmni_devices: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id)
		VALUES (
			$1, 
			COALESCE((SELECT MAX(entry_number) FROM journal_entries WHERE journal_id = $1), 0) + 1, 
			$2, 
			$3
		)`,
		req.JournalID, deviceID, req.EmployeeID)
	if err != nil {
		return 0, fmt.Errorf("insert journal_entry: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return deviceID, nil
}

func (r *DeviceRepository) RegisterDisk(ctx context.Context, req *model.RegisterDeviceRequest) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var deviceID int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO devices (device_type)
		VALUES ('ZMNI') 
		RETURNING id`,
		req.SerialNumber,
	).Scan(&deviceID)
	if err != nil {
		return 0, fmt.Errorf("insert device: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO disk_devices (device_id, disk_type, secrecy_level)
		VALUES ($1, $2, $3)`,
		deviceID,
		req.DiskType,
		req.SecrecyLevel,
	)
	if err != nil {
		return 0, fmt.Errorf("insert disk_devices: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO journal_entries (journal_id, entry_number, device_id, employee_id)
		VALUES (
			$1, 
			COALESCE((SELECT MAX(entry_number) FROM journal_entries WHERE journal_id = $1), 0) + 1, 
			$2, 
			$3
		)`,
		req.JournalID, deviceID, req.EmployeeID)
	if err != nil {
		return 0, fmt.Errorf("insert journal_entry: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return deviceID, nil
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
