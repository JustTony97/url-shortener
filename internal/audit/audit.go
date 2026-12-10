// Package audit предоставляет механизмы для логирования и отправки событий аудита.
package audit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/JustTony97/url-shortener.git/internal/logger"
	"github.com/JustTony97/url-shortener.git/internal/model"
)

// Observer определяет интерфейс подписчика на события аудита.
type Observer interface {
	Notify(model.AuditLogModel) error
}

// Publisher рассылает события аудита всем зарегистрированным подписчикам.
type Publisher struct {
	observers []Observer
}

// NewPublisher создает и возвращает новый экземпляр Publisher.
func NewPublisher() *Publisher {
	return &Publisher{}
}

// Register добавляет нового подписчика в список рассылки.
func (p *Publisher) Register(o Observer) {
	p.observers = append(p.observers, o)
}

// Close закрывает всех зарегистрированных подписчиков, которые реализуют io.Closer.
func (p *Publisher) Close() error {
	var errs []error
	for _, o := range p.observers {
		closer, ok := o.(io.Closer)
		if !ok {
			continue
		}
		err := closer.Close()
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Notify отправляет событие аудита всем зарегистрированным подписчикам.
func (p *Publisher) Notify(m model.AuditLogModel) {
	for _, o := range p.observers {
		err := o.Notify(m)
		if err != nil {
			logger.Log.Errorf("Observer %T failed: %v", o, err)
		}
	}
}

// FileObserver реализует интерфейс Observer для записи логов аудита в файл.
type FileObserver struct {
	file *os.File
	mu   sync.Mutex
}

// NewFileObserver создает и возвращает новый экземпляр FileObserver.
func NewFileObserver(filename string) (*FileObserver, error) {
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	return &FileObserver{
		file: f,
	}, nil
}

// Close закрывает файл логов аудита.
func (o *FileObserver) Close() error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.file != nil {
		return o.file.Close()
	}
	return nil
}

// Notify потокобезопасно записывает событие аудита в файл в формате JSON.
func (o *FileObserver) Notify(log model.AuditLogModel) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return json.NewEncoder(o.file).Encode(log)
}

// URLObserver реализует интерфейс Observer для отправки логов аудита по HTTP.
type URLObserver struct {
	URLPath string
	client  *http.Client
}

// NewURLObserver создает и возвращает новый экземпляр URLObserver.
func NewURLObserver(URLPath string) *URLObserver {
	return &URLObserver{
		URLPath: URLPath,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// Notify отправляет событие аудита POST-запросом на указанный URL.
func (u *URLObserver) Notify(log model.AuditLogModel) error {
	body, err := json.Marshal(log)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, u.URLPath, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := u.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("server returned bad status: %d", resp.StatusCode)
	}
	_, err = io.ReadAll(resp.Body)
	return err
}
