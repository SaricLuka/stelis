package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadLegacyTheme(t *testing.T) {
	file := File(filepath.Join(t.TempDir(), "tui.json"))
	if err := os.WriteFile(string(file), []byte(`{"theme":"default"}`), 0600); err != nil {
		t.Fatal(err)
	}
	settings, err := file.LoadOrCreate()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Theme != StelisTheme {
		t.Fatalf("legacy theme loaded as %q, want %q", settings.Theme, StelisTheme)
	}
}
