package model

import (
	"errors"
	"fmt"
)

// Стандартные ошибки доменной логики сервиса сокращения URL.
var (
	// ErrConflictURL возвращается при попытке сохранить URL, который уже есть в хранилище.
	ErrConflictURL = errors.New("url already exists")
	// ErrHashCollision возвращается при совпадении сгенерированного короткого идентификатора с уже существующим.
	ErrHashCollision = errors.New("hash collision")
)

// ErrConflictWithExistingURL представляет ошибку конфликта при добавлении дублирующегося URL
// и содержит идентификатор уже существующей короткой ссылки.
type ErrConflictWithExistingURL struct {
	ShortURL string
}

// Error возвращает строковое описание ошибки конфликта с указанием существующего короткого идентификатора.
func (e *ErrConflictWithExistingURL) Error() string {
	return fmt.Sprintf("original url already exists in database with short url: %s", e.ShortURL)
}

// Unwrap возвращает базовую ошибку ErrConflictURL для поддержки проверки через errors.Is.
func (e *ErrConflictWithExistingURL) Unwrap() error {
	return ErrConflictURL
}
