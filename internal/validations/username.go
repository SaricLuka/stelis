package validations

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]*$`)

var usernameRules = []rule{
	{"min=3", "Username must contain at least 3 characters."},
	{"max=32", "Username must contain at most 32 characters."},
	{"usernamechars", "Username must contain only letters, numbers, underscores, or hyphens."},
}

func init() {
	register("usernamechars", func(field validator.FieldLevel) bool {
		return usernamePattern.MatchString(field.Field().String())
	})
	registerField("username", Username)
}

// Username returns every failed username length or character requirement.
func Username(username string) []string {
	return checkRules(username, usernameRules)
}
