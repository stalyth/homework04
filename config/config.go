package config

import (
	"fmt"
	"os"
	"strings"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Config struct {
	Address      string
	DatabasePath string
	JWTSecret    string
}

func Load() Config {
	return Config{
		Address:      envOrDefault("SERVER_ADDRESS", ":8080"),
		DatabasePath: envOrDefault("DATABASE_PATH", "blog.db"),
		JWTSecret:    "123456",
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func OpenDatabase(path string) (*gorm.DB, error) {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	db, err := gorm.Open(sqlite.Open(path+separator+"_foreign_keys=on"), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open SQLite database %q: %w", path, err)
	}
	return db, nil
}
