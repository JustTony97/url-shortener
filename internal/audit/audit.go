// Package audit предоставляет механизмы для логирования и отправки событий аудита.
package audit

import (
	"bytes"
	"context"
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
	"github.com/JustTony97/url-shortener.git/internal/pool"
	"github.com/hashicorp/go-retryablehttp"
)

const defaultMaxWorkers = 10

// generate:reset
type bufferWrapper struct {
	buf bytes.Buffer
}

// Observer определяет интерфейс подписчика на события аудита.
type Observer interface {
	Notify(ctx context.Context, log model.AuditLogModel) error
}

// Publisher рассылает события аудита всем зарегистрированным подписчикам.
type Publisher struct {
	observers []Observer
	sem       chan struct{}
	wg        sync.WaitGroup
}

// NewPublisher создает и возвращает новый экземпляр Publisher.
func NewPublisher() *Publisher {
	return &Publisher{
		sem: make(chan struct{}, defaultMaxWorkers),
	}
}

// Register добавляет нового подписчика в список рассылки.
func (p *Publisher) Register(o Observer) {
	p.observers = append(p.observers, o)
}

// Close закрывает всех зарегистрированных подписчиков, которые реализуют io.Closer.
func (p *Publisher) Close() error {
	p.wg.Wait()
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
func (p *Publisher) Notify(ctx context.Context, m model.AuditLogModel) {
	auditCtx := context.WithoutCancel(ctx)
	for _, o := range p.observers {
		p.wg.Add(1)
		go func(o Observer) {
			defer p.wg.Done()
			p.sem <- struct{}{}
			defer func() { <-p.sem }()
			err := o.Notify(auditCtx, m)
			if err != nil {
				logger.Log.Errorf("Observer %T failed: %v", o, err)
			}
		}(o)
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
		err := o.file.Close()
		o.file = nil
		return err
	}
	return nil
}

// Notify потокобезопасно записывает событие аудита в файл в формате JSON.
func (o *FileObserver) Notify(ctx context.Context, log model.AuditLogModel) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return json.NewEncoder(o.file).Encode(log)
}

// URLObserver реализует интерфейс Observer для отправки логов аудита по HTTP с повторными попытками.
type URLObserver struct {
	URLPath string
	client  *retryablehttp.Client
	bufPool *pool.Pool[*bufferWrapper]
}

// NewURLObserver создает и возвращает новый экземпляр URLObserver.
func NewURLObserver(URLPath string) *URLObserver {
	rc := retryablehttp.NewClient()
	rc.RetryMax = 3
	rc.RetryWaitMin = 500 * time.Millisecond
	rc.RetryWaitMax = 5 * time.Second
	rc.HTTPClient.Timeout = 10 * time.Second
	rc.Logger = nil

	return &URLObserver{
		URLPath: URLPath,
		client:  rc,
		bufPool: pool.New(func() *bufferWrapper {
			return &bufferWrapper{}
		}),
	}
}

// Notify отправляет событие аудита POST-запросом на указанный URL.
func (u *URLObserver) Notify(ctx context.Context, log model.AuditLogModel) error {
	bw := u.bufPool.Get()
	defer u.bufPool.Put(bw)

	err := json.NewEncoder(&bw.buf).Encode(log)
	if err != nil {
		return err
	}

	req, err := retryablehttp.NewRequestWithContext(ctx, http.MethodPost, u.URLPath, bw.buf.Bytes())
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
