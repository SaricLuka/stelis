package envfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SaricLuka/stelis/internal/envfile"
)

func TestLoadPreservesEnvironment(t *testing.T) {
	t.Setenv("STELIS_TEST_EXISTING", "environment")
	t.Setenv("STELIS_TEST_EMPTY", "")
	t.Setenv("STELIS_TEST_FILE", "")
	if err := os.Unsetenv("STELIS_TEST_FILE"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("# Local settings\nSTELIS_TEST_EXISTING=file\nSTELIS_TEST_EMPTY=file\nSTELIS_TEST_FILE='value # with spaces $literal'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := envfile.Load(path); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"STELIS_TEST_EXISTING": "environment", "STELIS_TEST_EMPTY": "",
		"STELIS_TEST_FILE": "value # with spaces $literal",
	} {
		if got, ok := os.LookupEnv(key); !ok || got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
}

func TestMissingFile(t *testing.T) {
	if err := envfile.Load(filepath.Join(t.TempDir(), "missing")); err != nil {
		t.Fatal(err)
	}
}

func TestMalformedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("not a valid setting\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := envfile.Load(path); err == nil {
		t.Fatal("expected malformed file error")
	}
}
