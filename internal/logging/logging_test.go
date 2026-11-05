package logging_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/logging"
)

func TestFormatSelection(t *testing.T) {
	for _, format := range []string{"", "ecs", " ECS ", "text"} {
		t.Run(format, func(t *testing.T) {
			var output bytes.Buffer
			logger, err := logging.NewWithFormat(&output, slog.LevelInfo, format)
			if err != nil {
				t.Fatal(err)
			}
			logger.Debug("filtered")
			logger.With("component", "server").Error("Request failed", "error", errors.New("database unavailable"), "error.id", "test-id")
			line := strings.TrimSpace(output.String())
			if strings.Contains(line, "filtered") || strings.Count(line, "\n") != 0 {
				t.Fatalf("unexpected log output: %s", line)
			}
			if format == "text" {
				for _, field := range []string{" - \x1b[31mERROR\x1b[0m - [] - Request failed: database unavailable server"} {
					if !strings.Contains(line, field) {
						t.Fatalf("missing %q in text output: %s", field, line)
					}
				}
				if strings.Contains(line, "ecs.version") || json.Valid([]byte(line)) {
					t.Fatalf("expected text without ECS metadata: %s", line)
				}
			} else if !json.Valid([]byte(line)) || !strings.Contains(line, `"ecs.version":"9.5.0"`) {
				t.Fatalf("expected ECS JSON: %s", line)
			}
		})
	}
}

func TestInvalidFormat(t *testing.T) {
	var output bytes.Buffer
	logger, err := logging.NewWithFormat(&output, slog.LevelInfo, "invalid")
	if logger != nil || err == nil || !strings.Contains(err.Error(), "STELIS_LOG_FORMAT") {
		t.Fatalf("expected format configuration error, got logger=%v, err=%v", logger, err)
	}
}

func TestECSJSONOutput(t *testing.T) {
	var output bytes.Buffer
	logger := logging.New(&output, slog.LevelInfo)
	logger.Debug("filtered")
	logger.Error("Request failed", "error", errors.New("database unavailable"))
	logger.Info("Server stopped")

	lines := bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n"))
	if len(lines) != 2 {
		t.Fatalf("expected two JSON lines, got %d: %s", len(lines), output.String())
	}
	for _, line := range lines {
		var event map[string]json.RawMessage
		if err := json.Unmarshal(line, &event); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"@timestamp", "log.level", "message", "ecs.version", "log.origin"} {
			if _, ok := event[key]; !ok {
				t.Fatalf("missing ECS field %q: %s", key, line)
			}
		}
		for _, key := range []string{"time", "level", "msg", "source"} {
			if _, ok := event[key]; ok {
				t.Fatalf("unexpected default slog field %q: %s", key, line)
			}
		}
		var timestamp time.Time
		if err := json.Unmarshal(event["@timestamp"], &timestamp); err != nil || timestamp.IsZero() {
			t.Fatalf("invalid ECS timestamp: %s", line)
		}
	}
	var failure struct {
		Error struct{ Message, Type string }
	}
	if err := json.Unmarshal(lines[0], &failure); err != nil {
		t.Fatal(err)
	}
	if failure.Error.Message != "database unavailable" || failure.Error.Type != "*errors.errorString" {
		t.Fatalf("plain error did not use ECS fields: %s", lines[0])
	}
}

func TestEnvironmentLevel(t *testing.T) {
	t.Setenv("STELIS_LOG_FORMAT", "text")
	for _, tc := range []struct {
		name    string
		minimum slog.Level
	}{
		{"", slog.LevelInfo}, {"debug", slog.LevelDebug}, {"INFO", slog.LevelInfo}, {"warn", slog.LevelWarn}, {"error", slog.LevelError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("STELIS_LOG_LEVEL", tc.name)
			logger, err := logging.NewFromEnv(&bytes.Buffer{})
			if err != nil {
				t.Fatal(err)
			}
			for _, level := range []slog.Level{slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError} {
				if got := logger.Enabled(t.Context(), level); got != (level >= tc.minimum) {
					t.Errorf("enabled(%s) = %v", level, got)
				}
			}
		})
	}
	t.Setenv("STELIS_LOG_LEVEL", "invalid")
	if _, err := logging.NewFromEnv(&bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "STELIS_LOG_LEVEL") {
		t.Fatalf("expected level configuration error, got %v", err)
	}
}

func TestConfigureLogging(t *testing.T) {
	original := slog.Default()
	t.Cleanup(func() { slog.SetDefault(original) })
	var output bytes.Buffer
	logging.Bootstrap(&output)
	t.Setenv("STELIS_LOG_FORMAT", "invalid")
	t.Setenv("STELIS_LOG_LEVEL", "debug")
	if err := logging.Configure(&output); err == nil {
		t.Fatal("invalid configuration was accepted")
	}
	slog.Error("Bootstrap failure")
	var event map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(output.Bytes()), &event); err != nil {
		t.Fatal(err)
	}
	if event["ecs.version"] != "9.5.0" {
		t.Fatal("bootstrap ECS logger was replaced on configuration failure")
	}
	output.Reset()
	t.Setenv("STELIS_LOG_FORMAT", "text")
	if err := logging.Configure(&output); err != nil {
		t.Fatal(err)
	}
	slog.Debug("Configured logger")
	if !strings.Contains(output.String(), "DEBUG") || !strings.Contains(output.String(), "Configured logger") || json.Valid(bytes.TrimSpace(output.Bytes())) {
		t.Fatalf("configured text logger did not apply format and level: %s", output.String())
	}
}
