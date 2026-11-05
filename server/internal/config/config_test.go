package config_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/server/internal/config"
)

func cleanEnvironment(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"STELIS_SERVER_HOST", "STELIS_SERVER_PORT", "STELIS_AUTH_SESSION_LIFETIME",
		"STELIS_DATABASE_HOST", "STELIS_DATABASE_PORT", "STELIS_DATABASE_NAME",
		"STELIS_DATABASE_USER", "STELIS_DATABASE_PASSWORD", "STELIS_DATABASE_SSLMODE",
		"STELIS_DATABASE_LOG_QUERIES",
	} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDefaults(t *testing.T) {
	cleanEnvironment(t)
	got, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	want := config.Config{
		Server:   config.ServerConfig{Host: "127.0.0.1", Port: 3611},
		Auth:     config.AuthConfig{SessionLifetime: 24 * time.Hour},
		Database: config.DatabaseConfig{Host: "127.0.0.1", Port: 5432, Name: "stelis-db", SSLMode: "disable"},
	}
	if got != want {
		t.Fatalf("defaults: got %+v, want %+v", got, want)
	}
}

func TestEnvironmentSettings(t *testing.T) {
	cleanEnvironment(t)
	for key, value := range map[string]string{
		"STELIS_SERVER_HOST": "0.0.0.0", "STELIS_SERVER_PORT": "8080",
		"STELIS_AUTH_SESSION_LIFETIME": "30m", "STELIS_DATABASE_HOST": "db",
		"STELIS_DATABASE_PORT": "5433", "STELIS_DATABASE_NAME": "custom",
		"STELIS_DATABASE_USER": "app", "STELIS_DATABASE_PASSWORD": "  secret #$  ",
		"STELIS_DATABASE_SSLMODE": "require", "STELIS_DATABASE_LOG_QUERIES": "true",
	} {
		t.Setenv(key, value)
	}
	got, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	want := config.Config{
		Server:   config.ServerConfig{Host: "0.0.0.0", Port: 8080},
		Auth:     config.AuthConfig{SessionLifetime: 30 * time.Minute},
		Database: config.DatabaseConfig{Host: "db", Port: 5433, Name: "custom", User: "app", Password: "  secret #$  ", SSLMode: "require", LogQueries: true},
	}
	if got != want {
		t.Fatal("environment settings were not preserved")
	}
}

func TestInvalidSettings(t *testing.T) {
	for _, tc := range []struct{ key, value string }{
		{"STELIS_SERVER_HOST", " "}, {"STELIS_DATABASE_HOST", ""},
		{"STELIS_SERVER_PORT", "0"}, {"STELIS_SERVER_PORT", "65536"},
		{"STELIS_SERVER_PORT", "abc"}, {"STELIS_DATABASE_PORT", "-1"},
		{"STELIS_DATABASE_PORT", "65536"}, {"STELIS_DATABASE_PORT", ""},
		{"STELIS_AUTH_SESSION_LIFETIME", "0s"}, {"STELIS_AUTH_SESSION_LIFETIME", "-1h"},
		{"STELIS_AUTH_SESSION_LIFETIME", "tomorrow"}, {"STELIS_DATABASE_LOG_QUERIES", "maybe"},
	} {
		t.Run(tc.key+"/"+tc.value, func(t *testing.T) {
			cleanEnvironment(t)
			t.Setenv(tc.key, tc.value)
			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("expected error naming %s, got %v", tc.key, err)
			}
		})
	}
}
