package model

// APIShortenURLRequest описывает тело JSON-запроса для сокращения одной ссылки.
type APIShortenURLRequest struct {
	URL string `json:"url"`
}

// BatchItemRequest представляет отдельный элемент в пакетном запросе на сокращение ссылок.
type BatchItemRequest struct {
	CorrelationID string `json:"correlation_id"`
	OriginalURL   string `json:"original_url"`
}

// APIShortenURLsRequest представляет список ссылок для пакетного сокращения.
type APIShortenURLsRequest []BatchItemRequest
