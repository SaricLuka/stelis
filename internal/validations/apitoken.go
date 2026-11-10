package validations

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

var apiTokenRules = []rule{
	{"maxbytes=4096", "API token must contain at most 4096 bytes."},
	{"apitokenchars", "API token must not contain null characters."},
}

func init() {
	register("apitokenchars", func(field validator.FieldLevel) bool {
		return !strings.ContainsRune(field.Field().String(), '\x00')
	})
	registerField("apitoken", APIToken)
}

// APIToken validates a key without retaining its value. Empty means remove the key.
func APIToken(value string) []string {
	return checkRules(value, apiTokenRules)
}
