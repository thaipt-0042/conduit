package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/thaipt-0042/conduit/internal/config"
	"github.com/thaipt-0042/conduit/internal/handlers"
	"github.com/thaipt-0042/conduit/internal/repository"
	"github.com/thaipt-0042/conduit/internal/router"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server exited", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, sqlDB, err := openDB(cfg)
	if err != nil {
		return err
	}
	// Chạy khi run return, tức là sau khi server đã xử lý xong các request dở dang.
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Error("close database", "error", err)
			return
		}
		slog.Info("database closed")
	}()

	e := router.New(router.Handlers{
		User:    handlers.NewUserHandler(repository.NewUserRepository(db)),
		Article: handlers.NewArticleHandler(repository.NewArticleRepository(db)),
		Tag:     handlers.NewTagHandler(repository.NewTagRepository(db)),
	})
	for _, r := range e.Router().Routes() {
		e.Logger.Info("route", "method", r.Method, "path", r.Path)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sc := echo.StartConfig{
		Address:         ":" + cfg.Port,
		GracefulTimeout: 10 * time.Second,
	}
	return sc.Start(ctx, e)
}

// openDB kết nối PostgreSQL và cấu hình connection pool. Schema do golang-migrate
// quản lý (thư mục migrations/), không dùng AutoMigrate.
func openDB(cfg *config.Config) (*gorm.DB, *sql.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return nil, nil, fmt.Errorf("connect database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("get sql.DB: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)
	return db, sqlDB, nil
}
