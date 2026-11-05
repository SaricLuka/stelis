// Package logging configures ECS JSON or human-readable text logs.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

// Bootstrap installs ECS logging for failures before configuration is available.
func Bootstrap(output io.Writer) {
	slog.SetDefault(New(output, slog.LevelInfo))
}

// Configure installs logging from environment settings, preserving the current
// logger if the settings are invalid.
func Configure(output io.Writer) error {
	logger, err := NewFromEnv(output)
	if err != nil {
		return err
	}
	slog.SetDefault(logger)
	return nil
}

// NewFromEnv configures the format and minimum level from the environment.
func NewFromEnv(output io.Writer) (*slog.Logger, error) {
	var level slog.Level
	switch strings.ToLower(strings.TrimSpace(os.Getenv("STELIS_LOG_LEVEL"))) {
	case "debug":
		level = slog.LevelDebug
	case "", "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		return nil, fmt.Errorf("invalid STELIS_LOG_LEVEL: expected debug, info, warn, or error")
	}
	return NewWithFormat(output, level, os.Getenv("STELIS_LOG_FORMAT"))
}

// New creates a logger that writes one ECS 9.5.0 JSON event per line.
func New(output io.Writer, level slog.Leveler) *slog.Logger {
	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level:       level,
		AddSource:   true,
		ReplaceAttr: ecsAttribute,
	})
	return slog.New(handler).With("ecs.version", "9.5.0")
}

// NewWithFormat selects ECS JSON ("ecs" or empty) or human-readable "text" logs.
func NewWithFormat(output io.Writer, level slog.Leveler, format string) (*slog.Logger, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "ecs":
		return New(output, level), nil
	case "text":
		return slog.New(newTextHandler(output, level)), nil
	default:
		return nil, fmt.Errorf("invalid STELIS_LOG_FORMAT %q: expected ecs or text", format)
	}
}

func ecsAttribute(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) != 0 {
		return attr
	}
	switch attr.Key {
	case slog.TimeKey:
		return slog.Time("@timestamp", attr.Value.Time().UTC())
	case slog.LevelKey:
		return slog.String("log.level", strings.ToLower(attr.Value.String()))
	case slog.MessageKey:
		attr.Key = "message"
	case slog.SourceKey:
		source := attr.Value.Any().(*slog.Source)
		return slog.Group("log.origin",
			slog.Group("file", "name", source.File, "line", source.Line),
			slog.String("function", source.Function),
		)
	case "error":
		if err, ok := attr.Value.Any().(error); ok {
			return slog.Group("error",
				slog.String("message", err.Error()),
				slog.String("type", fmt.Sprintf("%T", err)),
			)
		}
	}
	return attr
}
