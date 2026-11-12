package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/SaricLuka/stelis/internal/validations"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
	Admin    AdminConfig
}

type AdminConfig struct {
	Username     string
	PasswordHash string
}

type AuthConfig struct {
	SessionLifetime time.Duration
}

type DatabaseConfig struct {
	Host       string
	Port       int
	Name       string
	User       string
	Password   string
	SSLMode    string
	LogQueries bool
}

type ServerConfig struct {
	Host string
	Port int
}

// Load reads backend settings from the environment, using defaults for unset values.
func Load() (Config, error) {
	serverPort, err := port("STELIS_SERVER_PORT", "3611")
	if err != nil {
		return Config{}, err
	}
	databasePort, err := port("STELIS_DATABASE_PORT", "5432")
	if err != nil {
		return Config{}, err
	}
	sessionLifetime, err := time.ParseDuration(value("STELIS_AUTH_SESSION_LIFETIME", "24h"))
	if err != nil || sessionLifetime <= 0 {
		return Config{}, fmt.Errorf("STELIS_AUTH_SESSION_LIFETIME must be a positive Go duration, such as 24h")
	}
	logQueries, err := strconv.ParseBool(value("STELIS_DATABASE_LOG_QUERIES", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("STELIS_DATABASE_LOG_QUERIES must be a boolean")
	}
	admin := AdminConfig{
		Username:     strings.TrimSpace(value("STELIS_ADMIN_USERNAME", "")),
		PasswordHash: strings.TrimSpace(value("STELIS_ADMIN_PASSWORD", "")),
	}
	if admin.Username != "" || admin.PasswordHash != "" {
		if messages := validations.Username(admin.Username); len(messages) > 0 {
			return Config{}, fmt.Errorf("STELIS_ADMIN_USERNAME: %s", strings.Join(messages, " "))
		}
		if messages := validations.BcryptHash(admin.PasswordHash); len(messages) > 0 {
			return Config{}, fmt.Errorf("STELIS_ADMIN_PASSWORD: %s", strings.Join(messages, " "))
		}
	}
	loaded := Config{
		Admin: admin,
		Auth:  AuthConfig{SessionLifetime: sessionLifetime},
		Server: ServerConfig{
			Host: strings.TrimSpace(value("STELIS_SERVER_HOST", "127.0.0.1")),
			Port: serverPort,
		},
		Database: DatabaseConfig{
			Host:       strings.TrimSpace(value("STELIS_DATABASE_HOST", "127.0.0.1")),
			Port:       databasePort,
			Name:       strings.TrimSpace(value("STELIS_DATABASE_NAME", "stelis-db")),
			User:       strings.TrimSpace(value("STELIS_DATABASE_USER", "")),
			Password:   value("STELIS_DATABASE_PASSWORD", ""),
			SSLMode:    value("STELIS_DATABASE_SSLMODE", "disable"),
			LogQueries: logQueries,
		},
	}
	if loaded.Server.Host == "" {
		return Config{}, fmt.Errorf("STELIS_SERVER_HOST must not be empty")
	}
	if loaded.Database.Host == "" {
		return Config{}, fmt.Errorf("STELIS_DATABASE_HOST must not be empty")
	}
	return loaded, nil
}

func value(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func port(key, fallback string) (int, error) {
	v, err := strconv.Atoi(value(key, fallback))
	if err != nil || v < 1 || v > 65535 {
		return 0, fmt.Errorf("%s must be an integer between 1 and 65535", key)
	}
	return v, nil
}
