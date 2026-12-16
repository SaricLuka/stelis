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

func TestPreferencesExcludeSessions(t *testing.T) {
	settings := LoadPreferences(`{"theme":"high-contrast","session":{"username":"alice","token":"old"}}`)
	if settings.Session != nil || settings.Theme != HighContrastTheme {
		t.Fatal("preferences restored a session or lost the theme")
	}
	settings.Session = &Session{Username: "alice", Token: "secret"}
	data, err := settings.Preferences()
	if err != nil {
		t.Fatal(err)
	}
	if data != `{"theme":"high-contrast"}` || settings.Session == nil {
		t.Fatal("saving preferences exposed or cleared the active session")
	}
}

func TestInvalidPreferencesUseDefaults(t *testing.T) {
	for _, input := range []string{"", "{", `{"theme":"unknown"}`} {
		if got := LoadPreferences(input); got.Theme != StelisTheme {
			t.Errorf("%q produced theme %q", input, got.Theme)
		}
	}
}
