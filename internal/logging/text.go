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
	prefix string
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
		fields = appendTextFields(fields, h.prefix, attr)
		return true
	})
	session := ""
	message := singleLine(record.Message)
	var values []string
	for _, field := range fields {
		value := textValue(field)
		key := "." + field.key
		switch {
		case strings.HasSuffix(key, ".error.message"):
			// Structured application errors already include the operation and cause.
			if value == message || strings.HasPrefix(value, message+":") {
				message = value
			} else if value != "" {
				message += ": " + value
			}
			continue
		case strings.HasSuffix(key, ".error"):
			if _, ok := field.value.Any().(error); ok {
				message += ": " + value
				continue
			}
		case strings.HasSuffix(key, ".error.type"), strings.HasSuffix(key, ".error.id"):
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
		clone.fields = appendTextFields(clone.fields, h.prefix, attr)
	}
	return &clone
}

func (h *textHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.prefix += name + "."
	return &clone
}

func appendTextFields(fields []textField, prefix string, attr slog.Attr) []textField {
	attr.Value = attr.Value.Resolve()
	if attr.Equal(slog.Attr{}) {
		return fields
	}
	if attr.Value.Kind() == slog.KindGroup {
		if attr.Key != "" {
			prefix += attr.Key + "."
		}
		for _, child := range attr.Value.Group() {
			fields = appendTextFields(fields, prefix, child)
		}
		return fields
	}
	return append(fields, textField{key: prefix + attr.Key, value: attr.Value})
}

func textValue(field textField) string {
	// HTTP request durations are stored as ECS nanoseconds; show readable units.
	if field.key == "event.duration" && field.value.Kind() == slog.KindInt64 {
		return time.Duration(field.value.Int64()).String()
	}
	return singleLine(field.value.String())
}

var textEscaper = strings.NewReplacer("\n", `\n`, "\r", `\r`, "\x1b", `\x1b`)

func singleLine(value string) string { return textEscaper.Replace(value) }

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
