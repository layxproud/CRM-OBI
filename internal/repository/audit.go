package repository

import (
	"context"
	"crm-obi/internal/model"
	"database/sql"
	"fmt"
)

type AuditRepository struct {
	db *sql.DB
}

func NewAuditRepository(db *sql.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

// Log пишет запись в audit_log. Вызывается из DeviceService после каждого изменения.
// Ошибка логируется но не возвращается — сбой аудита не должен отменять основную операцию.
func (r *AuditRepository) Log(ctx context.Context, entry model.AuditLogEntry) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO audit_log (entity, entity_id, action, old_value, new_value, user_id)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		entry.Entity, entry.EntityID, entry.Action,
		entry.OldValue, entry.NewValue, entry.UserID,
	)
	if err != nil {
		return fmt.Errorf("audit log: %w", err)
	}
	return nil
}

// GetByDevice возвращает историю изменений конкретного устройства.
// JOIN на users чтобы получить username — читаемее чем user_id.
// LEFT JOIN на случай если пользователь удалён — запись аудита остаётся.
func (r *AuditRepository) GetByDevice(ctx context.Context, deviceID int) ([]model.AuditEntry, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			a.id,
			a.entity,
			a.entity_id,
			a.action,
			a.old_value,
			a.new_value,
			COALESCE(u.username, 'удалён') AS username,
			a.created_at
		FROM audit_log a
		LEFT JOIN users u ON u.id = a.user_id
		WHERE a.entity = 'device' AND a.entity_id = $1
		ORDER BY a.created_at DESC`,
		deviceID,
	)
	if err != nil {
		return nil, fmt.Errorf("GetByDevice: %w", err)
	}
	defer rows.Close()

	var result []model.AuditEntry
	for rows.Next() {
		var e model.AuditEntry
		if err := rows.Scan(
			&e.ID, &e.Entity, &e.EntityID, &e.Action,
			&e.OldValue, &e.NewValue, &e.Username, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan audit entry: %w", err)
		}
		result = append(result, e)
	}
	return result, rows.Err()
}
