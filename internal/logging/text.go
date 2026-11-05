package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"
)

type textField struct {
	key   string
	value slog.Value
}

type textHandler struct {
	output io.Writer
	mu     *sync.Mutex
	level  slog.Leveler
	groups []string
	fields []textField
}

func newTextHandler(output io.Writer, level slog.Leveler) *textHandler {
	return &textHandler{output: output, mu: &sync.Mutex{}, level: level}
}

func (h *textHandler) Enabled(_ context.Context, level slog.Level) bool {
	minimum := slog.LevelInfo
	if h.level != nil {
		minimum = h.level.Level()
	}
	return level >= minimum
}

func (h *textHandler) Handle(_ context.Context, record slog.Record) error {
	fields := append([]textField(nil), h.fields...)
	record.Attrs(func(attr slog.Attr) bool {
		fields = appendTextFields(fields, h.groups, attr)
		return true
	})
	session := ""
	message := singleLine(record.Message)
	var values []string
	for _, field := range fields {
		value := textValue(field)
		switch {
		case field.key == "error.message" || strings.HasSuffix(field.key, ".error.message"):
			// Structured application errors already include the operation and cause.
			if value == message || strings.HasPrefix(value, message+":") {
				message = value
			} else if value != "" {
				message += ": " + value
			}
			continue
		case field.key == "error" || strings.HasSuffix(field.key, ".error"):
			if _, ok := field.value.Any().(error); ok {
				message += ": " + value
				continue
			}
		case field.key == "error.type" || field.key == "error.id" ||
			strings.HasSuffix(field.key, ".error.type") || strings.HasSuffix(field.key, ".error.id"):
			// Machine-oriented error metadata remains available in ECS output.
			continue
		}
		if field.key == "session.id" {
			if value != "" {
				session = value
			}
			continue
		}
		if value != "" {
			values = append(values, value)
		}
	}
	line := fmt.Sprintf("%s - %s%s\x1b[0m - [%s] - %s\n",
		record.Time.Format("2006-01-02 15:04:05.000"), levelColor(record.Level),
		record.Level.String(), session, strings.Join(append([]string{message}, values...), " "))
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.output, line)
	return err
}

func (h *textHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.fields = append([]textField(nil), h.fields...)
	for _, attr := range attrs {
		clone.fields = appendTextFields(clone.fields, h.groups, attr)
	}
	return &clone
}

func (h *textHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.groups = append(append([]string(nil), h.groups...), name)
	return &clone
}

func appendTextFields(fields []textField, groups []string, attr slog.Attr) []textField {
	attr.Value = attr.Value.Resolve()
	if attr.Equal(slog.Attr{}) {
		return fields
	}
	if attr.Value.Kind() == slog.KindGroup {
		if attr.Key != "" {
			groups = append(append([]string(nil), groups...), attr.Key)
		}
		for _, child := range attr.Value.Group() {
			fields = appendTextFields(fields, groups, child)
		}
		return fields
	}
	key := attr.Key
	if len(groups) > 0 {
		key = strings.Join(groups, ".") + "." + key
	}
	return append(fields, textField{key: key, value: attr.Value})
}

func textValue(field textField) string {
	// HTTP request durations are stored as ECS nanoseconds; show readable units.
	if field.key == "event.duration" && field.value.Kind() == slog.KindInt64 {
		return time.Duration(field.value.Int64()).String()
	}
	return singleLine(field.value.String())
}

func singleLine(value string) string {
	return strings.NewReplacer("\n", `\n`, "\r", `\r`, "\x1b", `\x1b`).Replace(value)
}

func levelColor(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return "\x1b[31m"
	case level >= slog.LevelWarn:
		return "\x1b[33m"
	case level >= slog.LevelInfo:
		return "\x1b[32m"
	default:
		return "\x1b[36m"
	}
}
