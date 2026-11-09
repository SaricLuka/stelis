package validations_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/validations"
)

func TestPasswordByteLimit(t *testing.T) {
	for _, test := range []struct {
		name     string
		password string
		want     []string
	}{
		{"ASCII boundary", "Ab1!" + strings.Repeat("a", 68), nil},
		{"ASCII over limit", "Ab1!" + strings.Repeat("a", 69), []string{"Password must contain at most 72 bytes."}},
		{"Unicode boundary", "Ab1!" + strings.Repeat("é", 34), nil},
		{"Unicode over limit", "Ab1!" + strings.Repeat("é", 35), []string{"Password must contain at most 72 bytes."}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := validations.Password(test.password); !reflect.DeepEqual(got, test.want) {
				t.Errorf("expected %v, got %v", test.want, got)
			}
		})
	}
}

func TestPasswordValidationAcceptsCharacterOrderAndSymbols(t *testing.T) {
	for _, password := range []string{"aA1!", "!1Aa", "1_aA", "A a1€", "Ab1😀", "\na\nA\n1\n!\n"} {
		if messages := validations.Password(password); len(messages) != 0 {
			t.Errorf("valid password rejected: %v", messages)
		}
	}
}
