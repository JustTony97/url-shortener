package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	_ "net/http/pprof"

	"github.com/JustTony97/url-shortener.git/internal/audit"
	"github.com/JustTony97/url-shortener.git/internal/config"
	"github.com/JustTony97/url-shortener.git/internal/handler"
	"github.com/JustTony97/url-shortener.git/internal/logger"
	"github.com/JustTony97/url-shortener.git/internal/middlewares"
	"github.com/JustTony97/url-shortener.git/internal/model"
	"github.com/JustTony97/url-shortener.git/internal/repository"
	"github.com/JustTony97/url-shortener.git/internal/service"
	"github.com/JustTony97/url-shortener.git/internal/worker"
	"github.com/go-chi/chi/v5"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

var (
	buildVersion string
	buildDate    string
	buildCommit  string
)

func main() {
	logger.InitLogger()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Build version: %s\n", cmp.Or(buildVersion, "N/A"))
	fmt.Printf("Build date: %s\n", cmp.Or(buildDate, "N/A"))
	fmt.Printf("Build commit: %s\n", cmp.Or(buildCommit, "N/A"))

	var repo repository.Repository
	var dbHandler handler.DB

	switch {
	case cfg.DatabaseDSN != "":
		db, err := initDB(cfg)
		if err != nil {
			logger.Log.Fatalf("Failed to initialize database: %v", err)
		}
		defer db.Close()

		logger.Log.Info("Using db repository")
		repo = repository.NewDatabaseRepository(db)
		dbHandler = db

	case cfg.FileStoragePath != "":
		logger.Log.Info("Using file repository")
		repo = repository.NewFileRepository(cfg)

	default:
		logger.Log.Info("Using memory repository")
		repo = repository.NewMemoryRepository()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	deleteTasksCh := make(chan model.DeleteURLTask, cfg.QueueCapacity)
	batchWorker := worker.NewURLBatchWorker(deleteTasksCh, cfg.BatchSize, cfg.BatchTimeout, repo)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		batchWorker.StartWorker()
	}()

	auditPublisher := initAudit(cfg)
	urlService := service.NewURLService(repo, cfg, deleteTasksCh, auditPublisher)
	r := initRouters(dbHandler, cfg, urlService)

	srv := &http.Server{
		Addr:    cfg.ServerAddr,
		Handler: r,
	}

	go func() {
		logger.Log.Infof("Starting listening on %s ...", cfg.ServerAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Log.Fatalf("HTTP server error: %v", err)
		}
	}()

	<-ctx.Done()
	logger.Log.Info("Shutdown signal received, stopping server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Log.Errorf("HTTP server forced to shutdown: %v", err)
	}

	close(deleteTasksCh)
	wg.Wait()

	if err := auditPublisher.Close(); err != nil {
		logger.Log.Errorf("Failed to close audit publisher: %v", err)
	}

	logger.Log.Info("Graceful shutdown completed")
}

func initAudit(cfg config.Config) *audit.Publisher {
	publisher := audit.NewPublisher()
	if cfg.AuditFile != "" {
		fileObserver, err := audit.NewFileObserver(cfg.AuditFile)
		if err != nil {
			logger.Log.Error("failed init file audit ", err)
		} else {
			publisher.Register(fileObserver)
		}
	}
	if cfg.AuditURL != "" {
		publisher.Register(audit.NewURLObserver(cfg.AuditURL))
	}
	return publisher
}

func initDB(cfg config.Config) (*sqlx.DB, error) {
	db, err := sqlx.Connect("pgx", cfg.DatabaseDSN)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create migrate driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(cfg.MigrationsPath, "postgres", driver)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("initialize migrations: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		_ = db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return db, nil
}

func initRouters(db handler.DB, cfg config.Config, u *service.URLService) http.Handler {
	r := chi.NewRouter()
	r.Use(middlewares.WithLogging)

	baseHandler := handler.NewBaseHandler(db)
	authHandler := handler.NewAuthHandler(cfg)
	urlHandler := handler.NewURLHandler(u, cfg)
	authMW := middlewares.NewAuthMiddleware(cfg)

	r.Mount("/debug/pprof", http.DefaultServeMux)

	r.Get("/{id}", urlHandler.RedirectURL)
	r.Post("/login", authHandler.Login)

	if db != nil {
		r.Get("/ping", baseHandler.Healthcheck)
	}

	r.Group(func(r chi.Router) {
		r.Use(middlewares.WithCompress)
		r.Use(middlewares.WithDecompress)
		r.Use(authMW.WithAuth)

		r.Post("/", urlHandler.ShortURL)
		r.Post("/api/shorten", urlHandler.ShortenURL)
		r.Post("/api/shorten/batch", urlHandler.ShortenURLs)
		r.Get("/api/user/urls", urlHandler.GetUserURLs)
	})

	r.Group(func(r chi.Router) {
		r.Use(authMW.WithAuth)

		r.Delete("/api/user/urls", urlHandler.DeleteUserURLs)
	})

	return r
}
