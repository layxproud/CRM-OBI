package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type AdminRepository struct {
	db *sql.DB
}

func NewAdminRepository(db *sql.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) GetOrphans(ctx context.Context) ([]model.OrphanDevice, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, device_type, serial_number, status, created_at
         FROM v_orphan_devices`)
	if err != nil {
		return nil, fmt.Errorf("GetOrphans: %w", err)
	}
	defer rows.Close()

	var result []model.OrphanDevice
	for rows.Next() {
		var d model.OrphanDevice
		if err := rows.Scan(&d.DeviceID, &d.DeviceType, &d.SerialNumber,
			&d.Status, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan orphan: %w", err)
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

func (r *AdminRepository) GetUnsigned(ctx context.Context) ([]model.Device, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT device_id, accounting_number, device_type, serial_number,
				status, last_name, department_name
        FROM v_unsigned_entries`)
	if err != nil {
		return nil, fmt.Errorf("GetUnsigned: %w", err)
	}
	defer rows.Close()
	return scanDevices(rows)
}

func (r *AdminRepository) GetReady(ctx context.Context) ([]model.Device, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT device_id, accounting_number, device_type, serial_number,
				status, last_name, department_name
        FROM v_ready_devices`)
	if err != nil {
		return nil, fmt.Errorf("GetReady: %w", err)
	}
	defer rows.Close()
	return scanDevices(rows)
}
