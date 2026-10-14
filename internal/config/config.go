package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server ServerConfig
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

	if err := settings.ReadInConfig(); err != nil {
		return Config{}, fmt.Errorf("load config: %w", err)
	}

	loaded := Config{
		Server: ServerConfig{
			Host: strings.TrimSpace(settings.GetString("server.host")),
			Port: settings.GetInt("server.port"),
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
