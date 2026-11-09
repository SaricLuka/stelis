package validations_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/validations"
)

func TestUsername(t *testing.T) {
	for _, test := range []struct {
		name, username string
		want           []string
	}{
		{"minimum", "abc", nil},
		{"maximum", strings.Repeat("a", 32), nil},
		{"allowed characters", "User-123_name", nil},
		{"empty", "", []string{"Username must contain at least 3 characters."}},
		{"short", "ab", []string{"Username must contain at least 3 characters."}},
		{"long", strings.Repeat("a", 33), []string{"Username must contain at most 32 characters."}},
		{"spaces", " user ", []string{"Username must contain only letters, numbers, underscores, or hyphens."}},
		{"punctuation", "user.name", []string{"Username must contain only letters, numbers, underscores, or hyphens."}},
		{"Unicode", "用戶名", []string{"Username must contain only letters, numbers, underscores, or hyphens."}},
		{"null", "ali\x00ce", []string{"Username must contain only letters, numbers, underscores, or hyphens."}},
		{"multiple errors", "é", []string{"Username must contain at least 3 characters.", "Username must contain only letters, numbers, underscores, or hyphens."}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := validations.Username(test.username); !reflect.DeepEqual(got, test.want) {
				t.Errorf("expected %v, got %v", test.want, got)
			}
			issues, err := validations.Struct(struct {
				Username string `json:"username" validate:"username"`
			}{Username: test.username})
			if err != nil {
				t.Fatal(err)
			}
			var messages []string
			for _, issue := range issues {
				if issue.Field != "username" {
					t.Errorf("unexpected field: %s", issue.Field)
				}
				messages = append(messages, issue.Message)
			}
			if !reflect.DeepEqual(messages, test.want) {
				t.Errorf("struct validation: expected %v, got %v", test.want, messages)
			}
		})
	}
}
