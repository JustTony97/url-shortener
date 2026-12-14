package handler

import (
	"context"
	"net/http"
	"time"
)

// DB определяет интерфейс для проверки доступности базы данных.
type DB interface {
	PingContext(ctx context.Context) error
}

// BaseHandler обрабатывает базовые служебные запросы приложения.
type BaseHandler struct {
	db DB
}

// NewBaseHandler создает и возвращает новый экземпляр BaseHandler.
func NewBaseHandler(db DB) *BaseHandler {
	return &BaseHandler{db: db}
}

// Healthcheck проверяет соединение с базой данных и возвращает статус 200 OK при успехе.
func (bh *BaseHandler) Healthcheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), time.Second*3)
	defer cancel()

	err := bh.db.PingContext(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
