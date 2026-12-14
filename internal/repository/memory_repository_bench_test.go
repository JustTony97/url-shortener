package repository

import (
	"context"
	"strconv"
	"testing"

	"github.com/JustTony97/url-shortener.git/internal/model"
)

func BenchmarkMemoryRepository_SetShortenedURL(b *testing.B) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	b.ReportAllocs()

	i := 0
	for b.Loop() {
		short := "short" + strconv.Itoa(i)
		_ = repo.SetShortenedURL(ctx, short, "https://yandex.ru", "user-1")
		i++
	}
}

func BenchmarkMemoryRepository_GetOriginalURL(b *testing.B) {
	repo := NewMemoryRepository()
	ctx := context.Background()
	_ = repo.SetShortenedURL(ctx, "abc12345", "https://yandex.ru", "user-1")

	b.ReportAllocs()

	for b.Loop() {
		_, _ = repo.GetOriginalURL(ctx, "abc12345")
	}
}

func BenchmarkMemoryRepository_SetShortenedURLs(b *testing.B) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	batch := make([]model.URL, 100)
	for i := 0; i < 100; i++ {
		batch[i] = model.URL{
			ShortURL:    "batch" + strconv.Itoa(i),
			OriginalURL: "https://yandex.ru",
		}
	}

	b.ReportAllocs()

	for b.Loop() {
		_ = repo.SetShortenedURLs(ctx, batch, "user-1")
	}
}

func BenchmarkMemoryRepository_GetUserURLs(b *testing.B) {
	repo := NewMemoryRepository()
	ctx := context.Background()

	for i := 0; i < 1000; i++ {
		uid := "other-user"
		if i%5 == 0 {
			uid = "target-user"
		}
		_ = repo.SetShortenedURL(ctx, "short"+strconv.Itoa(i), "https://yandex.ru", uid)
	}

	b.ReportAllocs()

	for b.Loop() {
		_, _ = repo.GetUserURLs(ctx, "target-user")
	}
}
