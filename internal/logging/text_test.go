package logging_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/logging"
)

func TestTextLayout(t *testing.T) {
	for _, tc := range []struct {
		level slog.Level
		color string
	}{
		{slog.LevelDebug, "36"}, {slog.LevelInfo, "32"}, {slog.LevelWarn, "33"}, {slog.LevelError, "31"},
	} {
		t.Run(tc.level.String(), func(t *testing.T) {
			var output bytes.Buffer
			logger, err := logging.NewWithFormat(&output, slog.LevelDebug, "text")
			if err != nil {
				t.Fatal(err)
			}
			record := slog.NewRecord(time.Date(2026, 11, 5, 17, 8, 6, 401000000, time.UTC), tc.level, "HTTP request", 0)
			record.AddAttrs(slog.Group("session", "id", "session-123"), slog.String("http.request.method", "GET"), slog.String("url.path", "/health"), slog.Int("http.response.status_code", 200), slog.Int64("event.duration", int64(2*time.Millisecond)))
			if err := logger.Handler().Handle(context.Background(), record); err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("2026-11-05 17:08:06.401 - \x1b[%sm%s\x1b[0m - [session-123] - HTTP request GET /health 200 2ms\n", tc.color, tc.level)
			if got := output.String(); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

type diagnosticError struct{}

func (diagnosticError) LogValue() slog.Value {
	return slog.GroupValue(slog.String("message", "Login failed: database unavailable"), slog.String("id", "error-123"))
}

func TestTextBoundFieldsAndGroups(t *testing.T) {
	var output bytes.Buffer
	logger, err := logging.NewWithFormat(&output, slog.LevelInfo, "text")
	if err != nil {
		t.Fatal(err)
	}
	bound := logger.With("session.id", "session-123").WithGroup("request")
	child := bound.With("method", "POST")
	child.Error("Login failed", slog.Any("error", diagnosticError{}))
	bound.Info("Other request")
	logger.Info("Startup", "url.full", "http://localhost:3611")
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	for i, want := range []string{
		" - [session-123] - Login failed: database unavailable POST",
		" - [session-123] - Other request",
		" - [] - Startup http://localhost:3611",
	} {
		if len(lines) != 3 || !strings.HasSuffix(lines[i], want) {
			t.Fatalf("unexpected output: %q", output.String())
		}
	}
}

func TestTextConcurrentWrites(t *testing.T) {
	var output bytes.Buffer
	logger, err := logging.NewWithFormat(&output, slog.LevelInfo, "text")
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for i := 0; i < 50; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			logger.With("session.id", fmt.Sprintf("session-%d", i)).Info("Message\ncontinued")
		}(i)
	}
	workers.Wait()
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 50 {
		t.Fatalf("expected 50 complete lines, got %d", len(lines))
	}
	for _, line := range lines {
		if !strings.Contains(line, " - \x1b[32mINFO\x1b[0m - [session-") || !strings.HasSuffix(line, `] - Message\ncontinued`) {
			t.Fatalf("invalid line: %q", line)
		}
	}
}
