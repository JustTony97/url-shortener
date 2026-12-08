package audit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/JustTony97/url-shortener.git/internal/logger"
	"github.com/JustTony97/url-shortener.git/internal/model"
)

type Observer interface {
	Notify(model.AuditLogModel) error
}

type Publisher struct {
	observers []Observer
}

func NewPublisher() *Publisher {
	return &Publisher{}
}

func (p *Publisher) Register(o Observer) {
	p.observers = append(p.observers, o)
}

func (p *Publisher) Notify(m model.AuditLogModel) {
	for _, o := range p.observers {
		err := o.Notify(m)
		if err != nil {
			logger.Log.Errorf("Observer %T failed: %v", o, err)
		}
	}
}

type FileObserver struct {
	filename string
	mu       sync.Mutex
}

func NewFileObserver(filename string) *FileObserver {
	return &FileObserver{
		filename: filename,
		mu:       sync.Mutex{},
	}
}

func (o *FileObserver) Notify(log model.AuditLogModel) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	f, err := os.OpenFile(o.filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	return json.NewEncoder(f).Encode(log)
}

type URLObserver struct {
	URLPath string
	client  *http.Client
}

func NewURLObserver(URLPath string) *URLObserver {
	return &URLObserver{
		URLPath: URLPath,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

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
