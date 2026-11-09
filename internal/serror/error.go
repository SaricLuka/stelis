// Package serror provides errors with structured diagnostic context.
package serror

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/google/uuid"
)

// Error records where an operation failed while preserving its cause.
type Error struct {
	Operation string
	File      string
	Line      int
	Time      time.Time
	Level     slog.Level
	// SessionID is a diagnostic identifier, never the session's bearer token.
	SessionID string
	pc        uintptr
	err       error
	uuid      string
}

// New accepts a string message or an error, optionally with additional causes.
// New(nil) and New(message, nil) return nil. Multiple causes use errors.Join.
// The first error captures the caller's source location and timestamp; later
// wrappers preserve those diagnostics. Do not include credentials in messages.
func New(value any, causes ...error) *Error {
	return newError(value, causes)
}

// Log adds diagnostic context to err and logs it. A nil error produces no entry.
// Existing diagnostic errors retain their original context.
func Log(err error) {
	newError(err, nil).Log()
}

func newError(value any, causes []error) *Error {
	var message string
	var err error
	switch value := value.(type) {
	case string:
		message = value
	case error:
		if original, ok := value.(*Error); ok && len(causes) == 0 {
			return original
		}
		causes = append([]error{value}, causes...)
	case nil:
		if len(causes) == 0 {
			return nil
		}
	default:
		panic("serror.New requires a string or an error")
	}
	if len(causes) > 0 {
		err = causes[0]
		if len(causes) > 1 {
			err = errors.Join(causes...)
		}
		if err == nil {
			return nil
		}
	}
	var original *Error
	if errors.As(err, &original) && original != nil {
		wrapped := *original
		wrapped.Operation = message
		wrapped.err = err
		return &wrapped
	}
	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])
	frame, _ := runtime.CallersFrames(pcs[:]).Next()
	return &Error{
		Operation: message,
		File:      frame.File,
		Line:      frame.Line,
		Time:      time.Now(),
		Level:     slog.LevelError,
		pc:        pcs[0],
		err:       err,
	}
}

func (e *Error) Error() string {
	if e.err == nil {
		return e.Operation
	}
	if e.Operation == "" {
		return e.err.Error()
	}
	return e.Operation + ": " + e.err.Error()
}

func (e *Error) Unwrap() error {
	return e.err
}

// UUID returns the error's identifier, or an empty string before its first log.
func (e *Error) UUID() string {
	return e.uuid
}

// Log writes the error and its captured context using the configured logger.
// It assigns a UUID on the first enabled log call and reuses it thereafter.
// A nil error produces no log entry.
func (e *Error) Log() {
	if e == nil {
		return
	}
	ctx := context.Background()
	logger := slog.Default()
	if !logger.Enabled(ctx, e.Level) {
		return
	}
	if e.uuid == "" {
		e.uuid = uuid.Must(uuid.NewV7()).String()
	}
	message := e.Operation
	if message == "" {
		message = e.Error()
	}
	record := slog.NewRecord(e.Time, e.Level, message, e.pc)
	record.AddAttrs(slog.Any("error", e))
	if e.SessionID != "" {
		record.AddAttrs(slog.Group("session", slog.String("id", e.SessionID)))
	}
	// Like slog's logging methods, leave output failures to the handler.
	_ = logger.Handler().Handle(ctx, record)
}

// LogValue emits ECS error fields. The message retains the full chain of causes.
func (e *Error) LogValue() slog.Value {
	var cause error = e
	for errors.Unwrap(cause) != nil {
		cause = errors.Unwrap(cause)
	}
	attrs := []slog.Attr{
		slog.String("message", e.Error()),
		slog.String("type", fmt.Sprintf("%T", cause)),
	}
	if uuidv7 := e.UUID(); uuidv7 != "" {
		attrs = append(attrs, slog.String("id", uuidv7))
	}
	return slog.GroupValue(attrs...)
}
