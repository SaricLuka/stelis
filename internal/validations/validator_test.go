package validations_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/validations"
)

type credentials struct {
	Username string `json:"username" validate:"username"`
	Password string `json:"password" validate:"password"`
}

func TestSharedStructValidation(t *testing.T) {
	input := credentials{Username: "ab", Password: strings.Repeat("a", 73)}
	issues, err := validations.Struct(input)
	if err != nil {
		t.Fatal(err)
	}
	want := []validations.FieldError{
		{Field: "username", Message: "Username must contain at least 3 characters."},
		{Field: "password", Message: "Password must contain at most 72 bytes."},
		{Field: "password", Message: "Password must contain at least one uppercase letter (A-Z)."},
		{Field: "password", Message: "Password must contain at least one number (0-9)."},
		{Field: "password", Message: "Password must contain at least one special character (punctuation or symbol)."},
	}
	if !reflect.DeepEqual(issues, want) {
		t.Fatalf("expected %v, got %v", want, issues)
	}
	if issues, err := validations.Struct(&credentials{Username: "user-name_1", Password: "Ab1!"}); err != nil || len(issues) != 0 {
		t.Fatalf("valid input rejected: %v, %v", issues, err)
	}
}

func TestStructInvalidUsage(t *testing.T) {
	if issues, err := validations.Struct("not a struct"); err == nil || issues != nil {
		t.Fatalf("expected usage error, got %v, %v", issues, err)
	}
}
