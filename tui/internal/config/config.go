// Package config stores the terminal UI's per-user settings.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"

	"github.com/SaricLuka/stelis/internal/contracts"
)

type Theme string

const (
	StelisTheme       Theme = "stelis"
	HighContrastTheme Theme = "high-contrast"
)

type Config struct {
	Theme         Theme                      `json:"theme"`
	CompactFooter bool                       `json:"compactFooter,omitempty"`
	Accounts      map[string]ChatPreferences `json:"accounts,omitempty"`
	Session       *Session                   `json:"session,omitempty"`
}

type Session struct {
	Username string `json:"username"`
	Token    string `json:"token"`
}

type ChatPreferences struct {
	Default contracts.ChatTarget           `json:"defaultChat,omitzero"`
	Chats   map[int64]contracts.ChatTarget `json:"chats,omitempty"`
}

// WithChatTarget copies the affected settings so a failed save leaves the current settings intact.
func (c Config) WithChatTarget(username string, chatID int64, target contracts.ChatTarget) Config {
	preferences := c.Accounts[username]
	if chatID == 0 {
		preferences.Default = target
	} else {
		chats := make(map[int64]contracts.ChatTarget, len(preferences.Chats)+1)
		maps.Copy(chats, preferences.Chats)
		chats[chatID] = target
		preferences.Chats = chats
	}
	return c.WithChatPreferences(username, preferences)
}

func (c Config) WithChatPreferences(username string, preferences ChatPreferences) Config {
	accounts := make(map[string]ChatPreferences, len(c.Accounts)+1)
	maps.Copy(accounts, c.Accounts)
	accounts[username] = preferences
	c.Accounts = accounts
	return c
}

type File string

func UserFile() (File, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return File(filepath.Join(dir, "stelis", "tui.json")), nil
}

func (f File) LoadOrCreate() (Config, error) {
	settings := Config{Theme: StelisTheme}
	data, err := os.ReadFile(string(f))
	if errors.Is(err, os.ErrNotExist) {
		// A hard link publishes a complete file and fails if another process created it first.
		switch err := f.write(settings, os.Link); {
		case err == nil:
			return settings, nil
		case !errors.Is(err, os.ErrExist):
			return Config{}, err
		}
		data, err = os.ReadFile(string(f))
	}
	if err != nil {
		return Config{}, err
	}

	settings, err = decode(data)
	if err != nil {
		return Config{}, fmt.Errorf("decode %s: %w", f, err)
	}
	return settings, nil
}

func decode(data []byte) (Config, error) {
	settings := Config{Theme: StelisTheme}
	if err := json.Unmarshal(data, &settings); err != nil {
		return Config{}, err
	}
	switch settings.Theme {
	case StelisTheme, HighContrastTheme:
	case "default":
		settings.Theme = StelisTheme
	default:
		return Config{}, fmt.Errorf("unknown theme %q", settings.Theme)
	}
	return settings, nil
}

// LoadPreferences ignores saved sessions and tolerates corrupt browser storage.
func LoadPreferences(data string) Config {
	settings, err := decode([]byte(data))
	if err != nil {
		return Config{Theme: StelisTheme}
	}
	settings.Session = nil
	return settings
}

// Preferences leaves the active session in memory only.
func (c Config) Preferences() (string, error) {
	c.Session = nil
	data, err := json.Marshal(c)
	return string(data), err
}

func (f File) Save(settings Config) error {
	// Replace the settings in one operation so readers see a complete old or new file.
	return f.write(settings, os.Rename)
}

func (f File) write(settings Config, publish func(string, string) error) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(string(f))
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tui-*.json")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() {
		// A rename consumes this name. After a link, remove the extra name.
		_ = os.Remove(name)
	}()

	_, writeErr := tmp.Write(append(data, '\n'))
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	return publish(name, string(f))
}
