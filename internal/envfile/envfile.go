// Package envfile loads optional local environment settings before startup.
package envfile

import (
	"errors"
	"fmt"
	"os"

	"github.com/subosito/gotenv"
)

// Load reads path without replacing existing environment variables.
// A missing file is allowed for deployments configured through the environment.
func Load(path string) error {
	if err := gotenv.Load(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load %s: %w", path, err)
	}
	return nil
}
