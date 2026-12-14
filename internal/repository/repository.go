package repository

import (
	"context"

	"github.com/JustTony97/url-shortener.git/internal/model"
)

// Repository определяет общий интерфейс для работы с хранилищем сокращенных ссылок.
type Repository interface {
	SetShortenedURL(ctx context.Context, shortenedURL string, originalURL string, userID string) error
	SetShortenedURLs(ctx context.Context, items []model.URL, userID string) error
	GetOriginalURL(ctx context.Context, shortenedURL string) (*model.URL, error)
	GetUserURLs(ctx context.Context, userID string) ([]model.URL, error)
	DeleteUserURLs(ctx context.Context, userIDs []string, shortURLs []string) error
}
