package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type DictionaryRepository struct {
	db *sql.DB
}

func NewDictionaryRepository(db *sql.DB) *DictionaryRepository {
	return &DictionaryRepository{db: db}
}

func (r *DictionaryRepository) GetDictionaries(ctx context.Context) (*model.Dictionaries, error) {
	var d model.Dictionaries
	var err error

	d.JournalTypes, err = r.fetchCodeDescription(ctx, "SELECT code, description FROM journal_types ORDER BY code")
	if err != nil {
		return nil, fmt.Errorf("journal_types: %w", err)
	}

	d.DeviceTypes, err = r.fetchCodeDescription(ctx, "SELECT code, description FROM device_types ORDER BY code")
	if err != nil {
		return nil, fmt.Errorf("device_types: %w", err)
	}

	d.DiskTypes, err = r.fetchCodeDescription(ctx, "SELECT code, description FROM disk_types ORDER BY code")
	if err != nil {
		return nil, fmt.Errorf("disk_types: %w", err)
	}

	d.SecrecyLevels, err = r.fetchCodeDescription(ctx, "SELECT code, description FROM secrecy_levels ORDER BY code")
	if err != nil {
		return nil, fmt.Errorf("secrecy_levels: %w", err)
	}

	d.DeviceStatuses, err = r.fetchCodeDescription(ctx, "SELECT code, description FROM device_statuses ORDER BY code")
	if err != nil {
		return nil, fmt.Errorf("device_statuses: %w", err)
	}

	return &d, nil
}

func (r *DictionaryRepository) fetchCodeDescription(ctx context.Context, query string) ([]model.CodeDescription, error) {
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.CodeDescription
	for rows.Next() {
		var cd model.CodeDescription
		if err := rows.Scan(&cd.Code, &cd.Description); err != nil {
			return nil, err
		}
		result = append(result, cd)
	}
	return result, rows.Err()
}
