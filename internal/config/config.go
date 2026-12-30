// Package config đọc cấu hình từ biến môi trường.
package config

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string

	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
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

	var err error
	if cfg.DBMaxOpenConns, err = positiveInt("DB_MAX_OPEN_CONNS", 25); err != nil {
		return nil, err
	}
	if cfg.DBMaxIdleConns, err = positiveInt("DB_MAX_IDLE_CONNS", 10); err != nil {
		return nil, err
	}
	if cfg.DBConnMaxLifetime, err = positiveDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute); err != nil {
		return nil, err
	}
	return cfg, nil
}

// positiveInt chỉ nhận số > 0, vì database/sql hiểu MaxOpenConns <= 0 là không giới hạn.
func positiveInt(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s phải là số nguyên dương, nhận được %q", key, v)
	}
	return n, nil
}

func positiveDuration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s phải là khoảng thời gian dương (ví dụ 30m), nhận được %q", key, v)
	}
	return d, nil
}
