// Package config đọc cấu hình từ biến môi trường.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
}

// Load đọc cấu hình từ biến môi trường. File .env (nếu có) chỉ bổ sung những
// biến chưa được đặt, không ghi đè biến môi trường thật.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("đọc file .env: %w", err)
	}

	cfg := &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        cmp.Or(os.Getenv("PORT"), "8080"),
	}
	if cfg.DatabaseURL == "" {
		return nil, errors.New("thiếu biến môi trường DATABASE_URL")
	}
	return cfg, nil
}
