package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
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

func Load(path string) (Config, error) {
	settings := viper.New()
	settings.SetConfigFile(path)
	settings.SetEnvPrefix("STELIS")
	settings.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	settings.AutomaticEnv()
	settings.SetDefault("auth.session_lifetime", "24h")

	if err := settings.ReadInConfig(); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}
	sessionLifetime, err := time.ParseDuration(settings.GetString("auth.session_lifetime"))
	if err != nil {
		return Config{}, fmt.Errorf("parse auth.session_lifetime: %w", err)
	}
	if sessionLifetime <= 0 {
		return Config{}, fmt.Errorf("auth.session_lifetime must be greater than zero")
	}

	loaded := Config{
		Auth: AuthConfig{SessionLifetime: sessionLifetime},
		Server: ServerConfig{
			Host: strings.TrimSpace(settings.GetString("server.host")),
			Port: settings.GetInt("server.port"),
		},
		Database: DatabaseConfig{
			Host:       strings.TrimSpace(settings.GetString("database.host")),
			Port:       settings.GetInt("database.port"),
			Name:       strings.TrimSpace(settings.GetString("database.name")),
			User:       strings.TrimSpace(settings.GetString("database.user")),
			Password:   settings.GetString("database.password"),
			SSLMode:    settings.GetString("database.sslmode"),
			LogQueries: settings.GetBool("database.log_queries"),
		},
	}
	if loaded.Server.Host == "" {
		return Config{}, fmt.Errorf("server.host must not be empty")
	}
	if loaded.Server.Port < 1 || loaded.Server.Port > 65535 {
		return Config{}, fmt.Errorf("server.port must be between 1 and 65535")
	}

	return loaded, nil
}
