package validations

import (
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/contracts"
)

func TestChatRules(t *testing.T) {
	for _, test := range []struct {
		value any
		valid bool
	}{
		{contracts.ChatSettings{ChatTarget: contracts.ChatTarget{ConnectionID: 1, Model: "model-1.0"}}, true},
		{contracts.ChatSettings{ChatTarget: contracts.ChatTarget{ConnectionID: 0, Model: "model"}}, false},
		{contracts.ChatSettings{ChatTarget: contracts.ChatTarget{ConnectionID: 1, Model: "../?key=secret"}}, false},
		{contracts.ChatSettings{ChatTarget: contracts.ChatTarget{ConnectionID: 1, Model: "model"}, Title: strings.Repeat("ž", 201)}, false},
		{contracts.NewMessage{Content: "Explain Go"}, true},
		{contracts.NewMessage{Content: "\u2003 "}, false},
		{contracts.NewMessage{Content: "hi\x00"}, false},
		{contracts.NewMessage{Content: strings.Repeat("ž", 16001)}, true},
	} {
		issues, err := Struct(test.value)
		if err != nil || (len(issues) == 0) != test.valid {
			t.Errorf("unexpected validation: %v, %v", issues, err)
		}
	}
}
