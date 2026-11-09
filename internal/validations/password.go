package validations

import (
	"regexp"
	"strconv"

	"github.com/go-playground/validator/v10"
)

var passwordRules = []rule{
	{"maxbytes=72", "Password must contain at most 72 bytes."},
	{"haslower", "Password must contain at least one lowercase letter (a-z)."},
	{"hasupper", "Password must contain at least one uppercase letter (A-Z)."},
	{"hasnumber", "Password must contain at least one number (0-9)."},
	{"hasspecial", "Password must contain at least one special character (punctuation or symbol)."},
}

func init() {
	register("maxbytes", func(field validator.FieldLevel) bool {
		limit, err := strconv.Atoi(field.Param())
		return err == nil && len(field.Field().String()) <= limit
	})
	for tag, pattern := range map[string]*regexp.Regexp{
		"haslower":   regexp.MustCompile(`[a-z]`),
		"hasupper":   regexp.MustCompile(`[A-Z]`),
		"hasnumber":  regexp.MustCompile(`[0-9]`),
		"hasspecial": regexp.MustCompile(`[\p{P}\p{S}]`),
	} {
		register(tag, func(field validator.FieldLevel) bool {
			return pattern.MatchString(field.Field().String())
		})
	}
	registerField("password", Password)
}

// Password returns every failed password requirement, without including its value.
func Password(password string) []string {
	return checkRules(password, passwordRules)
}
