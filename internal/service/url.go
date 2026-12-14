// Package service содержит бизнес-логику приложения для создания, получения и удаления сокращенных ссылок.
package service

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand"
	"strconv"
	"time"

	"github.com/JustTony97/url-shortener.git/internal/config"
	"github.com/JustTony97/url-shortener.git/internal/model"
)

// URLRepository определяет интерфейс хранилища данных для работы с сокращенными ссылками.
type URLRepository interface {
	GetOriginalURL(ctx context.Context, shortenedURL string) (*model.URL, error)
	SetShortenedURL(ctx context.Context, shortenedURL string, originalURL string, userID string) error
	SetShortenedURLs(ctx context.Context, items []model.URL, userID string) error
	GetUserURLs(ctx context.Context, userID string) ([]model.URL, error)
	DeleteUserURLs(ctx context.Context, userIDs []string, shortURLs []string) error
}

// AuditPublisher определяет интерфейс для отправки событий аудита.
type AuditPublisher interface {
	Notify(ctx context.Context, m model.AuditLogModel)
}

// URLService реализует бизнес-логику управления сокращенными ссылками.
type URLService struct {
	repo          URLRepository
	cfg           config.Config
	deleteTasksCh chan<- model.DeleteURLTask
	sem           chan struct{}
	audit         AuditPublisher
}

// NewURLService создает и возвращает новый экземпляр URLService.
func NewURLService(
	r URLRepository,
	c config.Config,
	ch chan<- model.DeleteURLTask,
	a AuditPublisher,
) *URLService {
	return &URLService{
		repo:          r,
		cfg:           c,
		deleteTasksCh: ch,
		sem:           make(chan struct{}, c.DeleteWorkersLimit),
		audit:         a,
	}
}

// GetOriginalURL возвращает информацию об оригинальной ссылке по ее короткому идентификатору и фиксирует событие перехода в аудите.
func (s *URLService) GetOriginalURL(ctx context.Context, shortenedURL string, userID string) (*model.URL, error) {
	urlObj, err := s.repo.GetOriginalURL(ctx, shortenedURL)
	if err != nil {
		return nil, err
	}
	if s.audit != nil && urlObj != nil && !urlObj.IsDeleted {
		s.audit.Notify(ctx, model.AuditLogModel{
			TS:     time.Now().Unix(),
			Action: model.ActionFollow,
			URL:    urlObj.OriginalURL,
			UserID: userID,
		})
	}
	return urlObj, nil
}

// CreateShortURL генерирует уникальный короткий идентификатор для ссылки, сохраняет ее в хранилище и отправляет событие в аудит.
func (s *URLService) CreateShortURL(ctx context.Context, originalURL string, userID string) (string, error) {
	var hashSalt string
	const attempts = 5

	for a := 0; a < attempts; a++ {
		shortenedURL, err := s.generateShortURL(originalURL, hashSalt)
		if err != nil {
			return "", err
		}

		err = s.repo.SetShortenedURL(ctx, shortenedURL, originalURL, userID)
		if err != nil {
			if errors.Is(err, model.ErrHashCollision) {
				hashSalt = strconv.Itoa(rand.Int())
				continue
			}
			if errors.Is(err, model.ErrConflictURL) {
				return shortenedURL, &model.ErrConflictWithExistingURL{ShortURL: shortenedURL}
			}
			return "", err
		}

		if s.audit != nil {
			s.audit.Notify(ctx, model.AuditLogModel{
				TS:     time.Now().Unix(),
				Action: model.ActionShorten,
				URL:    originalURL,
				UserID: userID,
			})
		}
		return shortenedURL, nil
	}

	return "", errors.New("failed to generate unique short url due to heavy collisions")
}

// CreateShortURLs пакетно создает сокращенные ссылки для переданного списка запросов.
func (s *URLService) CreateShortURLs(ctx context.Context, reqItems []model.BatchItemRequest, userID string) ([]model.BatchResponseItem, error) {
	if len(reqItems) == 0 {
		return nil, nil
	}

	responseItems := make([]model.BatchResponseItem, len(reqItems))
	uniqueURLs := make(map[string]model.URL)
	origToHash := make(map[string]string)
	hashToOrig := make(map[string]string)

	for i, reqItem := range reqItems {
		shortHash, err := s.resolveShortURL(reqItem.OriginalURL, origToHash, hashToOrig)
		if err != nil {
			return nil, fmt.Errorf("failed to process URL at index %d: %w", i, err)
		}

		responseItems[i] = model.BatchResponseItem{
			OriginalURL: reqItem.CorrelationID,
			ShortURL:    fmt.Sprintf("%s/%s", s.cfg.BaseURL, shortHash),
		}

		uniqueURLs[shortHash] = model.URL{
			ShortURL:    shortHash,
			OriginalURL: reqItem.OriginalURL,
		}
	}

	dbItems := make([]model.URL, 0, len(uniqueURLs))
	for _, u := range uniqueURLs {
		dbItems = append(dbItems, u)
	}

	if err := s.repo.SetShortenedURLs(ctx, dbItems, userID); err != nil {
		return nil, err
	}

	return responseItems, nil
}

func (s *URLService) resolveShortURL(originalURL string, origToHash, hashToOrig map[string]string) (string, error) {
	if existingHash, exists := origToHash[originalURL]; exists {
		return existingHash, nil
	}

	var hashSalt string
	const attempts = 5

	for a := 0; a < attempts; a++ {
		shortHash, err := s.generateShortURL(originalURL, hashSalt)
		if err != nil {
			return "", err
		}

		if _, existsHash := hashToOrig[shortHash]; existsHash {
			hashSalt = strconv.Itoa(rand.Int())
			continue
		}

		origToHash[originalURL] = shortHash
		hashToOrig[shortHash] = originalURL
		return shortHash, nil
	}

	return "", fmt.Errorf("failed to generate unique URL after %d attempts", attempts)
}

func (s *URLService) generateShortURL(originalURL string, hashSalt string) (string, error) {
	hash := fnv.New32a()
	_, err := hash.Write([]byte(originalURL + hashSalt))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum32()), nil
}

// GetUserURLs возвращает все сокращенные ссылки, созданные указанным пользователем.
func (s *URLService) GetUserURLs(ctx context.Context, userID string) ([]model.URL, error) {
	return s.repo.GetUserURLs(ctx, userID)
}

// DeleteUserURLs ставит задачу на асинхронное удаление списка сокращенных ссылок пользователя в очередь.
func (s *URLService) DeleteUserURLs(ctx context.Context, userID string, shortURLs []string) {
	task := model.DeleteURLTask{
		UserID:    userID,
		ShortURLs: shortURLs,
	}
	s.sem <- struct{}{}
	go func() {
		defer func() { <-s.sem }()
		s.deleteTasksCh <- task
	}()
}
