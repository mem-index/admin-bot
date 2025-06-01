package config

import (
	"errors"
	"fmt"
	"os"
)

type Config struct {
	BotToken string
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

var ErrNotFound = errors.New("env not found")

func (c *Config) Env() error {
	if err := getEnv(&c.BotToken, "TOKEN"); err != nil {
		return err
	}
	if err := getEnv(&c.Host, "DB_HOST"); err != nil {
		return err
	}
	if err := getEnv(&c.Port, "DB_PORT"); err != nil {
		return err
	}
	if err := getEnv(&c.User, "DB_USER"); err != nil {
		return err
	}
	if err := getEnv(&c.Password, "DB_PASSWD"); err != nil {
		return err
	}
	if err := getEnv(&c.Database, "DB_DATABASE"); err != nil {
		return err
	}
	return nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s",
		c.User, c.Password,
		c.Host, c.Port,
		c.Database,
	)
}

func getEnv(to *string, key string) error {
	if s := os.Getenv(key); s != "" {
		*to = s
		return nil
	}
	return fmt.Errorf("%s not found: %w", key, ErrNotFound)
}
