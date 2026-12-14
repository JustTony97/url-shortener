package mocks

import (
	"context"

	"github.com/JustTony97/url-shortener.git/internal/model"
	"github.com/stretchr/testify/mock"
)

// MockURLService является мок-реализацией интерфейса сервиса сокращения ссылок.
type MockURLService struct {
	mock.Mock
}

// GetOriginalURL имитирует получение оригинальной ссылки по ее короткому идентификатору.
func (m *MockURLService) GetOriginalURL(ctx context.Context, shortenedURL string, userID string) (*model.URL, error) {
	args := m.Called(ctx, shortenedURL, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.URL), args.Error(1)
}

// CreateShortURL имитирует создание новой сокращенной ссылки.
func (m *MockURLService) CreateShortURL(ctx context.Context, originalURL string, userID string) (string, error) {
	args := m.Called(ctx, originalURL, userID)
	return args.String(0), args.Error(1)
}

// CreateShortURLs имитирует пакетное создание сокращенных ссылок.
func (m *MockURLService) CreateShortURLs(ctx context.Context, reqItems []model.BatchItemRequest, userID string) ([]model.BatchResponseItem, error) {
	args := m.Called(ctx, reqItems, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.BatchResponseItem), args.Error(1)
}

// GetUserURLs имитирует получение списка всех сокращенных ссылок пользователя.
func (m *MockURLService) GetUserURLs(ctx context.Context, userID string) ([]model.URL, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]model.URL), args.Error(1)
}

// DeleteUserURLs имитирует постановку задачи на удаление списка ссылок пользователя.
func (m *MockURLService) DeleteUserURLs(ctx context.Context, userID string, shortURLs []string) {
	m.Called(ctx, userID, shortURLs)
}
