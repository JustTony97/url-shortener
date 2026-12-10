// Package mocks предоставляет мок-реализации интерфейсов репозитория и сервиса для тестирования.
package mocks

import (
	"context"

	"github.com/JustTony97/url-shortener.git/internal/model"
	"github.com/stretchr/testify/mock"
)

// MockURLRepository является мок-реализацией интерфейса хранилища ссылок.
type MockURLRepository struct {
	mock.Mock
}

// GetOriginalURL имитирует получение оригинальной ссылки по ее короткому идентификатору.
func (m *MockURLRepository) GetOriginalURL(ctx context.Context, shortenedURL string) (*model.URL, error) {
	args := m.Called(ctx, shortenedURL)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.URL), args.Error(1)
}

// SetShortenedURL имитирует сохранение новой пары короткой и оригинальной ссылок.
func (m *MockURLRepository) SetShortenedURL(ctx context.Context, shortenedURL string, originalURL string, userID string) error {
	args := m.Called(ctx, shortenedURL, originalURL, userID)
	return args.Error(0)
}

// SetShortenedURLs имитирует пакетное сохранение списка сокращенных ссылок.
func (m *MockURLRepository) SetShortenedURLs(ctx context.Context, items []model.URL, userID string) error {
	args := m.Called(ctx, items, userID)
	return args.Error(0)
}

// GetUserURLs имитирует получение списка всех сокращенных ссылок пользователя.
func (m *MockURLRepository) GetUserURLs(ctx context.Context, userID string) ([]model.URL, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.URL), args.Error(1)
}

// DeleteUserURLs имитирует удаление списка сокращенных ссылок пользователей.
func (m *MockURLRepository) DeleteUserURLs(ctx context.Context, userIDs []string, shortURLs []string) error {
	args := m.Called(ctx, userIDs, shortURLs)
	return args.Error(0)
}
