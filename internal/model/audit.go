package model

import "time"

// AuditEntry — одна запись в истории изменений.
// Username вместо UserID — история должна быть читаемой
// даже если пользователь удалён из системы.
type AuditEntry struct {
	ID        int       `json:"id"`
	Entity    string    `json:"entity"`
	EntityID  int       `json:"entity_id"`
	Action    string    `json:"action"`
	OldValue  *string   `json:"old_value,omitempty"`
	NewValue  *string   `json:"new_value,omitempty"`
	Username  string    `json:"username"` // имя пользователя, не id
	CreatedAt time.Time `json:"created_at"`
}

// AuditLogEntry — то что пишется при изменении (внутренняя структура).
// Отдельно от AuditEntry чтобы не путать запись и чтение.
type AuditLogEntry struct {
	Entity   string
	EntityID int
	Action   string
	OldValue *string
	NewValue *string
	UserID   int
}
