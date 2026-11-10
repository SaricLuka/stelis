package validations

import (
	"strings"
	"testing"
)

func TestAPIToken(t *testing.T) {
	for _, test := range []struct {
		value string
		valid bool
	}{
		{"", true}, {"sk-example", true}, {strings.Repeat("a", 4096), true},
		{strings.Repeat("a", 4097), false}, {strings.Repeat("é", 2049), false}, {"key\x00", false},
	} {
		issues, err := Struct(struct {
			Token *string `json:"token" validate:"omitempty,apitoken"`
		}{&test.value})
		if err != nil {
			t.Fatal(err)
		}
		if (len(issues) == 0) != test.valid {
			t.Errorf("unexpected validation result for %d-byte token", len(test.value))
		}
		for _, issue := range issues {
			if issue.Field != "token" || strings.Contains(issue.Message, test.value) && test.value != "" {
				t.Error("incorrect field or secret leaked")
			}
		}
	}
}
