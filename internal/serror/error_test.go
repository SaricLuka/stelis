package serror_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/logging"
	"github.com/SaricLuka/stelis/internal/serror"
)

func TestErrorLogFormats(t *testing.T) {
	original := slog.Default()
	t.Cleanup(func() { slog.SetDefault(original) })
	for _, format := range []string{"text", "ecs"} {
		t.Run(format, func(t *testing.T) {
			var output bytes.Buffer
			logger, err := logging.NewWithFormat(&output, slog.LevelInfo, format)
			if err != nil {
				t.Fatal(err)
			}
			slog.SetDefault(logger)
			failure := serror.New("Login failed", serror.New("get user by username", errors.New("no rows in result set")))
			failure.Log()
			const message = "Login failed: get user by username: no rows in result set"
			if format == "text" {
				if strings.Count(output.String(), "Login failed") != 1 || !strings.HasSuffix(output.String(), message+"\n") {
					t.Fatalf("unexpected text log: %q", output.String())
				}
				if strings.Contains(output.String(), failure.UUID()) || strings.Contains(output.String(), "errors.errorString") {
					t.Fatal("text output includes machine metadata")
				}
			} else {
				var event struct {
					Error struct{ Message, Type, ID string }
				}
				if err := json.Unmarshal(output.Bytes(), &event); err != nil {
					t.Fatal(err)
				}
				if event.Error.Message != message || event.Error.Type == "" || event.Error.ID != failure.UUID() {
					t.Fatal("ECS diagnostic metadata was not retained")
				}
			}
		})
	}
}

func TestNewPreservesOrigin(t *testing.T) {
	originalLogger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(originalLogger) })
	var output bytes.Buffer
	slog.SetDefault(logging.New(&output, slog.LevelDebug))
	cause := errors.New("database unavailable")
	original := serror.New("query user", cause)
	original.SessionID = "diagnostic-session"
	original.Level = slog.LevelWarn
	outer := serror.New("Login failed", fmt.Errorf("authenticate: %w", original))
	if outer.File != original.File || outer.Line != original.Line || !outer.Time.Equal(original.Time) || outer.Level != original.Level || outer.SessionID != original.SessionID {
		t.Fatal("outer wrapping changed origin diagnostics")
	}
	if !errors.Is(outer, cause) {
		t.Fatal("wrapping lost the original cause")
	}
	outer.Log()
	var event struct {
		Timestamp time.Time `json:"@timestamp"`
		Level     string    `json:"log.level"`
		Origin    struct {
			File struct {
				Name string
				Line int
			}
		} `json:"log.origin"`
		Error struct{ Message string }
	}
	if err := json.Unmarshal(output.Bytes(), &event); err != nil {
		t.Fatal(err)
	}
	if event.Origin.File.Name != original.File || event.Origin.File.Line != original.Line || !event.Timestamp.Equal(original.Time) || event.Level != "warn" {
		t.Fatalf("logged diagnostics differ from the origin: %s", output.String())
	}
	if event.Error.Message != "Login failed: authenticate: query user: database unavailable" {
		t.Fatalf("lost operation chain: %s", event.Error.Message)
	}
}

func TestNewMessage(t *testing.T) {
	originalLogger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(originalLogger) })
	for _, message := range []string{"password is empty", ""} {
		failure := serror.New(message)
		if failure == nil || failure.Error() != message || errors.Unwrap(failure) != nil {
			t.Fatalf("unexpected standalone error: %#v", failure)
		}
		if !strings.HasSuffix(failure.File, "error_test.go") || failure.Line == 0 || failure.Time.IsZero() {
			t.Fatal("standalone error did not capture its origin")
		}
		var output bytes.Buffer
		slog.SetDefault(logging.New(&output, slog.LevelInfo))
		failure.Log()
		var event struct {
			Error struct{ Message, Type, ID string }
		}
		if err := json.Unmarshal(output.Bytes(), &event); err != nil {
			t.Fatal(err)
		}
		if event.Error.Message != message || event.Error.Type != "*serror.Error" || event.Error.ID == "" {
			t.Fatalf("invalid standalone error diagnostics: %s", output.String())
		}
		wrapped := serror.New("verify password", failure)
		if !errors.Is(wrapped, failure) || wrapped.File != failure.File || wrapped.Line != failure.Line {
			t.Fatal("wrapping a standalone error lost its origin or cause")
		}
		var diagnostic *serror.Error
		if !errors.As(wrapped, &diagnostic) {
			t.Fatal("wrapped error does not support errors.As")
		}
	}
}

func TestNewNilCause(t *testing.T) {
	failure := serror.New("verify password", nil)
	if failure != nil {
		t.Fatal("nil cause must return nil")
	}
	failure.Log() // A nil diagnostic error must remain safe to log.
}

func TestNewMultipleCauses(t *testing.T) {
	first, second := errors.New("first"), errors.New("second")
	failure := serror.New("operation", first, second)
	if !errors.Is(failure, first) || !errors.Is(failure, second) {
		t.Fatal("multiple causes were not retained")
	}
}

func TestNewFromError(t *testing.T) {
	originalLogger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(originalLogger) })
	cause := errors.New("database unavailable")
	for _, format := range []string{"text", "ecs"} {
		t.Run(format, func(t *testing.T) {
			var output bytes.Buffer
			logger, err := logging.NewWithFormat(&output, slog.LevelInfo, format)
			if err != nil {
				t.Fatal(err)
			}
			slog.SetDefault(logger)
			failure := serror.New(cause)
			if failure.Error() != cause.Error() || !errors.Is(failure, cause) {
				t.Fatal("error message or cause was not preserved")
			}
			if !strings.HasSuffix(failure.File, "error_test.go") || failure.Line == 0 || failure.Time.IsZero() {
				t.Fatal("error did not capture its origin")
			}
			failure.Log()
			if format == "text" {
				if strings.Count(output.String(), cause.Error()) != 1 {
					t.Fatalf("expected the error message once: %s", output.String())
				}
			} else {
				var event struct {
					Message string
					Error   struct{ Message string }
				}
				if err := json.Unmarshal(output.Bytes(), &event); err != nil {
					t.Fatal(err)
				}
				if event.Message != cause.Error() || event.Error.Message != cause.Error() {
					t.Fatalf("unexpected logged message: %s", output.String())
				}
			}
			if serror.New(failure) != failure {
				t.Fatal("existing diagnostic error was not retained")
			}
			wrapped := fmt.Errorf("authenticate: %w", failure)
			diagnostic := serror.New(wrapped)
			if diagnostic.Error() != wrapped.Error() || !errors.Is(diagnostic, cause) || diagnostic.File != failure.File || diagnostic.Line != failure.Line {
				t.Fatal("wrapped error lost its message, cause, or origin")
			}
		})
	}
}

func TestNewFromNilError(t *testing.T) {
	var cause error
	var diagnostic *serror.Error
	for _, failure := range []*serror.Error{serror.New(nil), serror.New(cause), serror.New(diagnostic)} {
		if failure != nil {
			t.Fatal("nil error must return nil")
		}
		failure.Log()
	}
}

func TestLog(t *testing.T) {
	originalLogger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(originalLogger) })
	var output bytes.Buffer
	slog.SetDefault(logging.New(&output, slog.LevelInfo))
	serror.Log(nil)
	var diagnostic *serror.Error
	serror.Log(diagnostic)
	if output.Len() != 0 {
		t.Fatal("nil errors must not produce log entries")
	}

	cause := errors.New("database unavailable")
	_, file, line, _ := runtime.Caller(0)
	serror.Log(cause)
	var event struct {
		Origin struct {
			File struct {
				Name string
				Line int
			}
		} `json:"log.origin"`
		Error struct{ Message, ID string }
	}
	if err := json.Unmarshal(output.Bytes(), &event); err != nil {
		t.Fatal(err)
	}
	if event.Origin.File.Name != file || event.Origin.File.Line != line+1 || event.Error.Message != cause.Error() || event.Error.ID == "" {
		t.Fatalf("log did not preserve the message or capture its caller: %s", output.String())
	}

	output.Reset()
	diagnostic = serror.New("query user", cause)
	serror.Log(diagnostic)
	if err := json.Unmarshal(output.Bytes(), &event); err != nil {
		t.Fatal(err)
	}
	if event.Origin.File.Name != diagnostic.File || event.Origin.File.Line != diagnostic.Line || event.Error.ID != diagnostic.UUID() {
		t.Fatal("logging an existing diagnostic error changed its origin or identifier")
	}
}
