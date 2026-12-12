package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL string
}

func Load() (*Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return nil, fmt.Errorf("a variável DATABASE_URL não está definida")
	}

	return &Config{
		DatabaseURL: databaseURL,
	}, nil
}
