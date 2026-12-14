package handler_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/JustTony97/url-shortener.git/internal/config"
	"github.com/JustTony97/url-shortener.git/internal/handler"
	"github.com/JustTony97/url-shortener.git/internal/middlewares"
	"github.com/JustTony97/url-shortener.git/internal/model"
	"github.com/go-chi/chi/v5"
)

type mockURLService struct{}

// GetOriginalURL имитирует получение оригинальной ссылки из хранилища.
func (m *mockURLService) GetOriginalURL(_ context.Context, shortenedURL string, _ string) (*model.URL, error) {
	if shortenedURL == "abc12345" {
		return &model.URL{
			ShortURL:    "abc12345",
			OriginalURL: "https://yandex.ru",
		}, nil
	}
	return nil, nil
}

// CreateShortURL имитирует создание короткой ссылки.
func (m *mockURLService) CreateShortURL(_ context.Context, _ string, _ string) (string, error) {
	return "abc12345", nil
}

// CreateShortURLs имитирует пакетное создание коротких ссылок.
func (m *mockURLService) CreateShortURLs(_ context.Context, reqItems []model.BatchItemRequest, _ string) ([]model.BatchResponseItem, error) {
	res := make([]model.BatchResponseItem, len(reqItems))
	for i, item := range reqItems {
		res[i] = model.BatchResponseItem{
			OriginalURL: item.CorrelationID,
			ShortURL:    "http://localhost:8080/batch1",
		}
	}
	return res, nil
}

// GetUserURLs имитирует получение всех ссылок пользователя.
func (m *mockURLService) GetUserURLs(_ context.Context, _ string) ([]model.URL, error) {
	return []model.URL{
		{ShortURL: "abc12345", OriginalURL: "https://yandex.ru"},
	}, nil
}

// DeleteUserURLs имитирует постановку задачи на удаление ссылок пользователя.
func (m *mockURLService) DeleteUserURLs(_ context.Context, _ string, _ []string) {}

// ExampleURLHandler_ShortURL демонстрирует сокращение ссылки через POST / (text/plain).
func ExampleURLHandler_ShortURL() {
	cfg := config.Config{BaseURL: "http://localhost:8080", JWTSecret: "secret"}
	h := handler.NewURLHandler(&mockURLService{}, cfg)
	authMW := middlewares.NewAuthMiddleware(cfg)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString("https://yandex.ru"))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()

	authMW.WithAuth(http.HandlerFunc(h.ShortURL)).ServeHTTP(rec, req)

	fmt.Println(rec.Code)
	fmt.Println(rec.Body.String())

	// Output:
	// 201
	// http://localhost:8080/abc12345
}

// ExampleURLHandler_ShortenURL демонстрирует сокращение ссылки через POST /api/shorten (JSON).
func ExampleURLHandler_ShortenURL() {
	cfg := config.Config{BaseURL: "http://localhost:8080", JWTSecret: "secret"}
	h := handler.NewURLHandler(&mockURLService{}, cfg)
	authMW := middlewares.NewAuthMiddleware(cfg)

	body := `{"url":"https://yandex.ru"}`
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	authMW.WithAuth(http.HandlerFunc(h.ShortenURL)).ServeHTTP(rec, req)

	fmt.Println(rec.Code)
	fmt.Print(rec.Body.String())

	// Output:
	// 201
	// {"result":"http://localhost:8080/abc12345"}
}

// ExampleURLHandler_RedirectURL демонстрирует получение исходного URL и редирект через GET /{id}.
func ExampleURLHandler_RedirectURL() {
	cfg := config.Config{BaseURL: "http://localhost:8080"}
	h := handler.NewURLHandler(&mockURLService{}, cfg)

	r := chi.NewRouter()
	r.Get("/{id}", h.RedirectURL)

	req := httptest.NewRequest(http.MethodGet, "/abc12345", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	fmt.Println(rec.Code)
	fmt.Println(rec.Header().Get("Location"))

	// Output:
	// 307
	// https://yandex.ru
}
