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
	err := r.db.QueryRowContext(ctx,
		`SELECT device_id, accounting_number, device_type, serial_number,
            	status, last_name, department_name
        FROM v_devices
        WHERE accounting_number = $1`, number,
	).Scan(&d.DeviceID, &d.AccountingNumber, &d.DeviceType, &d.SerialNumber,
		&d.Status, &d.LastName, &d.DepartmentName)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("GetByAccountingNumber: %w", err)
	}
	return &d, nil
}

func (r *DeviceRepository) GetByLastName(ctx context.Context, lastName string) ([]model.Device, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT device_id, accounting_number, device_type, serial_number,
				status, last_name, department_name
        FROM v_active_devices
        WHERE last_name ILIKE $1
		ORDER BY last_name, accounting_number`, "%"+lastName+"%")
	if err != nil {
		return nil, fmt.Errorf("GetByLastName: %w", err)
	}
	defer rows.Close()
	return scanDevices(rows)
}

func (r *DeviceRepository) GetByDepartment(ctx context.Context, deptID int) ([]model.Device, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT device_id, accounting_number, device_type, serial_number,
				status, last_name, department_name
        FROM v_active_devices
        WHERE department_id = $1
		ORDER BY last_name, accounting_number`, deptID)
	if err != nil {
		return nil, fmt.Errorf("GetByDepartment: %w", err)
	}
	defer rows.Close()
	return scanDevices(rows)
}

func (r *DeviceRepository) PostMNI(ctx context.Context, req *model.PostDeviceRequest) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var deviceID int

	err = tx.QueryRowContext(ctx,
		`INSERT INTO devices (device_type, serial_number)
		VALUES ('MNI', $1) RETURNING id`,
		req.SerialNumber).Scan(&deviceID)
	if err != nil {
		return 0, fmt.Errorf("insert device: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO mni_devices (device_id, name, old_inventory_number)
		VALUES ($1, $2, $3)`, deviceID, req.Name, req.OldInventoryNumber)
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
		)`, req.JournalID, deviceID, req.EmployeeID)
	if err != nil {
		return 0, fmt.Errorf("insert journal_entry: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return deviceID, nil
}

func (r *DeviceRepository) PostZMNI(ctx context.Context, req *model.PostDeviceRequest) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var deviceID int
	err = tx.QueryRowContext(ctx,
		`INSERT INTO devices (device_type, serial_number)
		VALUES ('ZMNI', $1) RETURNING id`,
		req.SerialNumber).Scan(&deviceID)
	if err != nil {
		return 0, fmt.Errorf("insert device: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO zmni_devices (device_id, factory_number, pin, password)
		VALUES ($1, $2, $3, $4)`,
		deviceID, req.FactoryNumber, req.PIN, req.Password)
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
		)`, req.JournalID, deviceID, req.EmployeeID)
	if err != nil {
		return 0, fmt.Errorf("insert journal_entry: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return deviceID, nil
}

func (r *DeviceRepository) PostDisk(ctx context.Context, req *model.PostDeviceRequest) (int, error) {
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
		req.SerialNumber).Scan(&deviceID)
	if err != nil {
		return 0, fmt.Errorf("insert device: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO disk_devices (device_id, disk_type, secrecy_level)
		VALUES ($1, $2, $3)`, deviceID, req.DiskType, req.SecrecyLevel)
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
		)`, req.JournalID, deviceID, req.EmployeeID)
	if err != nil {
		return 0, fmt.Errorf("insert journal_entry: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return deviceID, nil
}

func (r *DeviceRepository) Sign(ctx context.Context, deviceID int) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`UPDATE devices SET status = 'ACTIVE' WHERE id = $1`, deviceID)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE journal_entries SET signed = TRUE
	WHERE device_id = $1 AND signed = FALSE`, deviceID)
	if err != nil {
		return fmt.Errorf("update signed: %w", err)
	}

	return tx.Commit()
}

func (r *DeviceRepository) UpdateStatus(ctx context.Context, deviceID int, req *model.UpdateStatusRequest) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE devices SET status = $1 WHERE id = $2`, req.Status, deviceID)
	return err
}

func (r *DeviceRepository) UpdateEmployee(ctx context.Context, deviceID int, req *model.UpdateEmployeeRequest) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE journal_entries SET employee_id = $1 WHERE device_id = $2`,
		req.EmployeeID, deviceID)
	return err
}

func scanDevices(rows *sql.Rows) ([]model.Device, error) {
	var result []model.Device
	for rows.Next() {
		var d model.Device
		if err := rows.Scan(
			&d.DeviceID, &d.AccountingNumber, &d.DeviceType, &d.SerialNumber,
			&d.Status, &d.LastName, &d.DepartmentName,
		); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		result = append(result, d)
	}
	return result, rows.Err()
}
