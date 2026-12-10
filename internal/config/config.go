// Package config отвечает за загрузку и хранение конфигурации приложения.
package config

import (
	"flag"
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config содержит параметры конфигурации сервера, хранилища, авторизации и аудита.
type Config struct {
	ServerAddr         string        `env:"SERVER_ADDRESS"`
	BaseURL            string        `env:"BASE_URL"`
	FileStoragePath    string        `env:"FILE_STORAGE_PATH"`
	DatabaseDSN        string        `env:"DATABASE_DSN"`
	MigrationsPath     string        `env:"MIGRATIONS_PATH"`
	JWTSecret          string        `env:"JWT_SECRET"`
	JWTExp             time.Duration `env:"JWT_EXP"`
	QueueCapacity      int           `env:"QUEUE_CAPACITY"`
	BatchSize          int           `env:"BATCH_SIZE"`
	BatchTimeout       time.Duration `env:"BATCH_TIMEOUT"`
	DeleteWorkersLimit int           `env:"DELETE_WORKERS_LIMIT"`
	AuditFile          string        `env:"AUDIT_FILE"`
	AuditURL           string        `env:"AUDIT_URL"`
}

// Load считывает настройки из флагов командной строки и переменных окружения.
func Load() (Config, error) {
	var cfg Config

	flag.StringVar(&cfg.ServerAddr, "a", ":8080", "Server address")
	flag.StringVar(&cfg.BaseURL, "b", "http://localhost:8080", "Base URL for short links redirection")
	flag.StringVar(&cfg.FileStoragePath, "f", "", "Path for file storage")
	flag.StringVar(&cfg.DatabaseDSN, "d", "", "Database dsn")
	flag.StringVar(&cfg.MigrationsPath, "m", "file://./migrations", "Migrations path")
	flag.StringVar(&cfg.JWTSecret, "jwt-secret", "supersecretkey", "JWT Secret key")
	flag.DurationVar(&cfg.JWTExp, "jwt-exp", 3*time.Hour, "JWT Token expiration duration")
	flag.IntVar(&cfg.QueueCapacity, "q-cap", 1000, "Queue capacity")
	flag.IntVar(&cfg.BatchSize, "b-size", 100, "Batch size")
	flag.DurationVar(&cfg.BatchTimeout, "b-timeout", 1*time.Second, "Batch timeout")
	flag.IntVar(&cfg.DeleteWorkersLimit, "dw-limit", 100, "Delete workers limit")
	flag.StringVar(&cfg.AuditFile, "audit-file", "", "Audit log file path")
	flag.StringVar(&cfg.AuditURL, "audit-url", "", "Audit log remote URL")

	flag.Parse()

	if err := env.Parse(&cfg); err != nil {
		return cfg, fmt.Errorf("parse env config: %w", err)
	}

	return cfg, nil
}
