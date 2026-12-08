package repository

import (
	"context"
	"sync"

	"github.com/JustTony97/url-shortener.git/internal/model"
)

// MemoryRepository реализует интерфейс хранилища ссылок в оперативной памяти.
type MemoryRepository struct {
	cache map[string]model.URL
	mu    sync.RWMutex
}

// NewMemoryRepository создает и возвращает новый экземпляр MemoryRepository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		cache: make(map[string]model.URL),
	}
}

// SetShortenedURL сохраняет новую пару короткой и оригинальной ссылок пользователя в память.
func (r *MemoryRepository) SetShortenedURL(ctx context.Context, shortenedURL string, originalURL string, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cache[shortenedURL] = model.URL{
		ShortURL:    shortenedURL,
		OriginalURL: originalURL,
		UserID:      userID,
	}
	return nil
}

// GetOriginalURL ищет и возвращает запись об оригинальной ссылке из памяти по ее короткому идентификатору.
func (r *MemoryRepository) GetOriginalURL(ctx context.Context, shortenedURL string) (*model.URL, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	urlData, ok := r.cache[shortenedURL]
	if !ok {
		return nil, nil
	}
	return &urlData, nil
}

// SetShortenedURLs пакетно сохраняет список сокращенных ссылок пользователя в память.
func (r *MemoryRepository) SetShortenedURLs(ctx context.Context, items []model.URL, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, item := range items {
		item.UserID = userID
		r.cache[item.ShortURL] = item
	}
	return nil
}

// GetUserURLs возвращает из памяти все сокращенные ссылки, принадлежащие указанному пользователю.
func (r *MemoryRepository) GetUserURLs(ctx context.Context, userID string) ([]model.URL, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	count := 0
	for _, item := range r.cache {
		if item.UserID == userID {
			count++
		}
	}
	if count == 0 {
		return nil, nil
	}

	userURLs := make([]model.URL, 0, count)
	for _, item := range r.cache {
		if item.UserID == userID {
			userURLs = append(userURLs, item)
		}
	}
	return userURLs, nil
}

// DeleteUserURLs помечает переданные ссылки пользователей как удаленные в оперативной памяти.
func (r *MemoryRepository) DeleteUserURLs(ctx context.Context, userIDs []string, shortURLs []string) error {
	if len(shortURLs) == 0 {
		return nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for i := 0; i < len(shortURLs); i++ {
		sURL := shortURLs[i]
		uID := userIDs[i]

		if urlData, exists := r.cache[sURL]; exists {
			if urlData.UserID == uID {
				urlData.IsDeleted = true
				r.cache[sURL] = urlData
			}
		}
	}

	return nil
}
