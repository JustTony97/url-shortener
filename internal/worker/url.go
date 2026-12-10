// Package worker реализует фоновых обработчиков задач приложения.
package worker

import (
	"context"
	"time"

	"github.com/JustTony97/url-shortener.git/internal/logger"
	"github.com/JustTony97/url-shortener.git/internal/model"
)

// URLRepository определяет интерфейс хранилища для пакетного удаления ссылок.
type URLRepository interface {
	DeleteUserURLs(ctx context.Context, userIDs []string, shortURLs []string) error
}

// URLBatchWorker накапливает задачи на удаление ссылок и выполняет их пакетно по размеру или таймауту.
type URLBatchWorker struct {
	tasksChan <-chan model.DeleteURLTask
	batchSize int
	timeout   time.Duration
	repo      URLRepository
}

// NewURLBatchWorker создает и возвращает новый экземпляр URLBatchWorker.
func NewURLBatchWorker(tasksChan <-chan model.DeleteURLTask, batchSize int, timeout time.Duration, repo URLRepository) *URLBatchWorker {
	return &URLBatchWorker{
		tasksChan: tasksChan,
		batchSize: batchSize,
		timeout:   timeout,
		repo:      repo,
	}
}

func (bw *URLBatchWorker) flushBatch(batch []model.DeleteURLTask) {
	if len(batch) == 0 {
		return
	}
	logger.Log.Info("Flushing butch!")
	totalLines := 0
	for _, t := range batch {
		totalLines += len(t.ShortURLs)
	}

	userIDs := make([]string, 0, totalLines)
	shortURLs := make([]string, 0, totalLines)

	for _, task := range batch {
		for _, url := range task.ShortURLs {
			userIDs = append(userIDs, task.UserID)
			shortURLs = append(shortURLs, url)
		}
	}
	err := bw.repo.DeleteUserURLs(context.Background(), userIDs, shortURLs)
	if err != nil {
		logger.Log.Error(err)
	}
}

// StartWorker запускает основной цикл чтения задач из канала и их пакетной обработки.
func (bw *URLBatchWorker) StartWorker() {
	batch := make([]model.DeleteURLTask, 0, bw.batchSize)

	ticker := time.NewTicker(bw.timeout)
	defer ticker.Stop()

	for {
		select {
		case task, ok := <-bw.tasksChan:
			if !ok {
				logger.Log.Info("Channel is closed!")
				bw.flushBatch(batch)
				return
			}
			batch = append(batch, task)

			if len(batch) >= bw.batchSize {
				bw.flushBatch(batch)
				batch = make([]model.DeleteURLTask, 0, bw.batchSize)
				ticker.Reset(bw.timeout)

			}
		case <-ticker.C:
			bw.flushBatch(batch)
			batch = make([]model.DeleteURLTask, 0, bw.batchSize)
		}
	}
}
