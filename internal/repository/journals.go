package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type JournalRepository struct {
	db *sql.DB
}

func NewJournalRepository(db *sql.DB) *JournalRepository {
	return &JournalRepository{db: db}
}

func (r *JournalRepository) GetJournals(ctx context.Context) ([]model.Journal, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, journal_number, journal_type, journal_type_description, 
		total_entries, active_entries, ready_entries, last_entry_number
		FROM v_journal_summary`)
	if err != nil {
		return nil, fmt.Errorf("GetJournals: %w", err)
	}
	defer rows.Close()

	var result []model.Journal
	for rows.Next() {
		var j model.Journal
		if err := rows.Scan(
			&j.ID, &j.Name, &j.JournalNumber, &j.JournalType, &j.JournalTypeDescription,
			&j.TotalEntries, &j.ActiveEntries, &j.ReadyEntries, &j.LastEntryNumber,
		); err != nil {
			return nil, fmt.Errorf("scan journal: %w", err)
		}
		result = append(result, j)
	}
	return result, rows.Err()
}

func (r *JournalRepository) PostJournal(ctx context.Context, req *model.PostJournalRequest) (*model.PostJournalResponse, error) {
	var resp model.PostJournalResponse
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO journals (name, journal_number, journal_type) VALUES ($1, $2, $3) RETURNING id`,
		req.Name, req.JournalNumber, req.JournalType).Scan(&resp.ID)
	if err != nil {
		return nil, fmt.Errorf("insert journal: %w", err)
	}

	return &resp, nil
}

func (r *JournalRepository) GetJournalEntries(ctx context.Context, id int) ([]model.Device, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT device_id, accounting_number, device_type, serial_number, 
				status, last_name, department_name
		FROM v_devices
		WHERE journal_id = $1
		ORDER BY entry_number`, id)
	if err != nil {
		return nil, fmt.Errorf("GetJournalEntries: %w", err)
	}
	defer rows.Close()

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
