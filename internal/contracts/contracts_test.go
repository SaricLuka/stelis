package contracts_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/validations"
)

// Exercise the same imports and payloads a Go frontend uses, without server code.
func TestSharedRequestValidation(t *testing.T) {
	for _, input := range []any{
		contracts.Credentials{Username: "alice", Password: "Secret1!"},
		contracts.ConnectionSettings{Name: "Local", ProviderID: 3},
		contracts.ProviderSettings{Name: "Local AI", BaseURL: "http://localhost:8080/v1", ProtocolID: 1},
	} {
		issues, err := validations.Struct(input)
		if err != nil || len(issues) != 0 {
			t.Fatalf("valid request rejected: %v, %v", issues, err)
		}
	}
	issues, err := validations.Struct(contracts.Credentials{Username: "ab", Password: "lowercase"})
	if err != nil || len(issues) == 0 {
		t.Fatalf("invalid request accepted: %v, %v", issues, err)
	}
}

func TestSharedResponseJSON(t *testing.T) {
	for _, test := range []struct {
		value any
		want  string
	}{
		{contracts.Token{SessionToken: "session"}, `{"sessionToken":"session"}`},
		{contracts.Health{Version: "test"}, `{"stelis":"test"}`},
		{contracts.Connections{}, `[]`},
		{contracts.Providers{}, `[]`},
		{contracts.Protocols{}, `[]`},
	} {
		data, err := json.Marshal(test.value)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != test.want {
			t.Errorf("got %s, want %s", data, test.want)
		}
	}
	secret := "private-credential"
	connections := contracts.Connections{{ID: 12, Name: "Work", TokenEncrypted: &secret}}
	data, err := json.Marshal(connections)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), secret) || strings.Contains(string(data), "TokenEncrypted") {
		t.Fatal("connection response exposes credentials")
	}
	var decoded contracts.Connections
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 1 || decoded[0].ID != 12 || decoded[0].Name != "Work" || decoded[0].TokenEncrypted != nil {
		t.Fatalf("unexpected response: %+v", decoded)
	}
	for _, value := range []any{models.User{PasswordHash: secret}, models.Session{TokenHash: []byte(secret)}} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "Hash") {
			t.Fatalf("model exposes a hash: %s", data)
		}
	}
}
