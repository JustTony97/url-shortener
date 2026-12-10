// Package model содержит структуры данных, модели запросов, ответов и событий аудита.
package model

// ActionType определяет тип действия пользователя для журнала аудита.
type ActionType string

// Константы допустимых типов действий для журнала аудита.
const (
	ActionShorten ActionType = "shorten"
	ActionFollow  ActionType = "follow"
)

// AuditLogModel описывает структуру записи события для отправки в систему аудита.
type AuditLogModel struct {
	TS     int64      `json:"ts"`
	Action ActionType `json:"action"`
	UserID string     `json:"user_id,omitempty"`
	URL    string     `json:"url"`
}
