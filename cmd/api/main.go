package main

import (
	"fmt"
	"log/slog"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/thaipt-0042/conduit/internal/config"
	"github.com/thaipt-0042/conduit/internal/handlers"
	"github.com/thaipt-0042/conduit/internal/models"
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

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.Article{}, &models.Comment{}, &models.Tag{}); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	e := router.New(router.Handlers{
		User:    handlers.NewUserHandler(repository.NewUserRepository(db)),
		Article: handlers.NewArticleHandler(repository.NewArticleRepository(db)),
		Tag:     handlers.NewTagHandler(repository.NewTagRepository(db)),
	})
	for _, r := range e.Router().Routes() {
		e.Logger.Info("route", "method", r.Method, "path", r.Path)
	}

	return e.Start(":" + cfg.Port)
}
