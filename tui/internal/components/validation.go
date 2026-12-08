package components

import (
	"errors"
	"strings"
)

// FieldValidator adapts a shared rule to Huh, which accepts one error per field.
func FieldValidator(validate func(string) []string) func(string) error {
	return func(value string) error {
		messages := validate(value)
		if len(messages) == 0 {
			return nil
		}
		return errors.New(strings.Join(messages, " "))
	}
}
