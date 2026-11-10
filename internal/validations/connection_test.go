package validations

import "testing"

func TestConnectionRules(t *testing.T) {
	for _, test := range []struct {
		value string
		valid bool
	}{
		{"Local AI", true}, {"界", true}, {"", false}, {" \u00a0\t", false}, {"a\x00b", false},
	} {
		if got := len(ConnectionName(test.value)) == 0; got != test.valid {
			t.Errorf("ConnectionName(%q) valid = %v", test.value, got)
		}
	}
}
