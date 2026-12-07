package model

type ActionType string

const (
	ActionShorten ActionType = "shorten"
	ActionFollow  ActionType = "follow"
)

type AuditLogModel struct {
	TS     int64      `json:"ts"`
	Action ActionType `json:"action"`
	UserID string     `json:"user_id,omitempty"`
	URL    string     `json:"url"`
}
