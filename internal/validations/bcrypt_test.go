package validations

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestBcryptHash(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("Secret1!"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for _, prefix := range []string{"$2a$", "$2b$", "$2y$"} {
		if messages := BcryptHash(prefix + string(hash)[4:]); len(messages) != 0 {
			t.Fatalf("valid hash rejected: %v", messages)
		}
	}
	for _, value := range []string{"", "Secret1!", string(hash)[:59], string(hash) + "x", "$2x$" + string(hash)[4:], "$2a$03$" + string(hash)[7:], "$2a$32$" + string(hash)[7:], string(hash)[:59] + "!"} {
		messages := BcryptHash(value)
		if len(messages) == 0 {
			t.Fatal("invalid bcrypt hash accepted")
		}
		if value != "" && strings.Contains(strings.Join(messages, " "), value) {
			t.Fatal("validation exposes input")
		}
	}
}
