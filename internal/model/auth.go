// Package model содержит структуры данных, модели запросов и ответов, а также типы ошибок приложения.
package model

import (
	"github.com/golang-jwt/jwt/v4"
)

// Claims представляет полезную нагрузку (payload) JWT-токена для авторизации пользователя.
type Claims struct {
	jwt.RegisteredClaims
	UserID string
}
