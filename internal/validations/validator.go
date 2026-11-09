// Package validations provides input validation shared by the server and TUI.
package validations

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()
var fieldRules = map[string]func(string) []string{}

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	return v
}

type rule struct {
	tag     string
	message string
}

func checkRules(value string, rules []rule) []string {
	var messages []string
	for _, rule := range rules {
		if validate.Var(value, rule.tag) != nil {
			messages = append(messages, rule.message)
		}
	}
	return messages
}

func register(tag string, rule validator.Func) {
	if err := validate.RegisterValidation(tag, rule); err != nil {
		panic(err) // Invalid rule registration is a programming error.
	}
}

// registerField connects a string validation rule and its messages to a tag.
// Rule files register themselves during package initialization, before use.
func registerField(tag string, rule func(string) []string) {
	register(tag, func(field validator.FieldLevel) bool {
		return len(rule(field.Field().String())) == 0
	})
	fieldRules[tag] = rule
}

// FieldError describes a failed rule without retaining the submitted value.
type FieldError struct {
	Field   string
	Message string
}

// Struct validates validate tags and returns messages for each failed field rule.
// A non-nil error indicates invalid validator usage, rather than invalid input.
func Struct(value any) ([]FieldError, error) {
	err := validate.Struct(value)
	if err == nil {
		return nil, nil
	}
	var failures validator.ValidationErrors
	if !errors.As(err, &failures) {
		return nil, err
	}

	var result []FieldError
	for _, failure := range failures {
		messages := []string{failure.Field() + " is invalid."}
		if rule, ok := fieldRules[failure.Tag()]; ok {
			messages = rule(reflect.ValueOf(failure.Value()).String())
		}
		field := failure.Namespace()
		if _, path, ok := strings.Cut(field, "."); ok {
			field = path
		}
		for _, message := range messages {
			result = append(result, FieldError{Field: field, Message: message})
		}
	}
	return result, nil
}
