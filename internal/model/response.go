package model

// APIShortenURLResponse описывает тело JSON-ответа при сокращении одной ссылки.
type APIShortenURLResponse struct {
	Result string `json:"result"`
}

// BatchResponseItem представляет отдельный элемент в ответе на пакетное сокращение ссылок.
type BatchResponseItem struct {
	OriginalURL string `json:"correlation_id"`
	ShortURL    string `json:"short_url"`
}

// APIShortenBatchResponse представляет список результатов пакетного сокращения ссылок.
type APIShortenBatchResponse []BatchResponseItem

// UserBatchResponseItem представляет пару оригинальной и сокращенной ссылок пользователя.
type UserBatchResponseItem struct {
	OriginalURL string `json:"original_url"`
	ShortURL    string `json:"short_url"`
}

// APIUserShortenBatchResponse представляет список всех сокращенных ссылок пользователя.
type APIUserShortenBatchResponse []UserBatchResponseItem
