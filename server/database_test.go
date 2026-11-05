package server

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/logging"
	"github.com/SaricLuka/stelis/server/internal/config"
	"github.com/jackc/pgx/v5/tracelog"
)

func TestDatabaseLogLevels(t *testing.T) {
	pool, err := newDatabasePool(context.Background(), config.DatabaseConfig{Host: "127.0.0.1", Port: 5432, Name: "test", SSLMode: "disable", LogQueries: true})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tracer, ok := pool.Config().ConnConfig.Tracer.(*tracelog.TraceLog)
	if !ok {
		t.Fatal("expected database tracer")
	}
	original := slog.Default()
	t.Cleanup(func() { slog.SetDefault(original) })
	for _, minimum := range []slog.Level{slog.LevelInfo, slog.LevelDebug} {
		var output bytes.Buffer
		logger, err := logging.NewWithFormat(&output, minimum, "text")
		if err != nil {
			t.Fatal(err)
		}
		slog.SetDefault(logger)
		for _, level := range []tracelog.LogLevel{tracelog.LogLevelDebug, tracelog.LogLevelInfo, tracelog.LogLevelWarn, tracelog.LogLevelError} {
			tracer.Logger.Log(context.Background(), level, "Query", map[string]any{"sql": "SELECT 1"})
		}
		if minimum == slog.LevelInfo {
			if output.Len() != 0 {
				t.Fatalf("database events should be hidden at INFO: %s", output.String())
			}
		} else {
			lines := strings.Split(strings.TrimSpace(output.String()), "\n")
			if len(lines) != 4 {
				t.Fatalf("expected 4 events, got %d", len(lines))
			}
			for _, line := range lines {
				if !strings.Contains(line, "\x1b[36mDEBUG\x1b[0m") {
					t.Fatalf("event is not DEBUG: %s", line)
				}
			}
		}
	}
}
