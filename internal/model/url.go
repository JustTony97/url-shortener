package model

// URL представляет запись о сокращенной ссылке в хранилище.
type URL struct {
	UUID        string `json:"uuid" db:"uuid"`
	ShortURL    string `json:"short_url" db:"short_url"`
	OriginalURL string `json:"original_url" db:"original_url"`
	UserID      string `json:"user_id" db:"user_id"`
	IsDeleted   bool   `db:"is_deleted"`
}

// DeleteURLTask описывает задачу на асинхронное удаление списка коротких ссылок пользователя.
type DeleteURLTask struct {
	UserID    string
	ShortURLs []string
}
