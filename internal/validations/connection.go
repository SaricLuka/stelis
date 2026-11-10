package validations

import (
	"strings"
)

func init() {
	registerField("connectionname", ConnectionName)
}

func ConnectionName(value string) []string {
	if strings.TrimSpace(value) == "" || strings.ContainsRune(value, '\x00') {
		return []string{"Connection name must be nonblank and contain no null characters."}
	}
	return nil
}
