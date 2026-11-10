package apiconnection

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-jose/go-jose/v4"
)

func TestTokenEncryption(t *testing.T) {
	const token, password = "sk-private-provider-key", "Account1!"
	first, err := encryptToken(token, password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := encryptToken(token, password)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || strings.Contains(first, token) || strings.Contains(first, password) {
		t.Fatal("encryption is deterministic or exposes secrets")
	}
	firstParts, secondParts := strings.Split(first, "."), strings.Split(second, ".")
	if len(firstParts) != 5 || len(secondParts) != 5 {
		t.Fatal("expected compact JWE")
	}
	if firstParts[0] == secondParts[0] || firstParts[2] == secondParts[2] {
		t.Fatal("encryption reused its salt or nonce")
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(firstParts[0])
	if err != nil {
		t.Fatal(err)
	}
	var header struct {
		Algorithm  string `json:"alg"`
		Encryption string `json:"enc"`
		Iterations int    `json:"p2c"`
		Salt       string `json:"p2s"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		t.Fatal(err)
	}
	salt, err := base64.RawURLEncoding.DecodeString(header.Salt)
	if err != nil || len(salt) < 16 {
		t.Fatal("missing encryption salt")
	}
	if header.Algorithm != string(jose.PBES2_HS512_A256KW) || header.Encryption != string(jose.A256GCM) || header.Iterations != tokenEncryptionIterations {
		t.Fatalf("unexpected encryption settings: %s", headerBytes)
	}
	encrypted, err := jose.ParseEncrypted(first, []jose.KeyAlgorithm{jose.PBES2_HS512_A256KW}, []jose.ContentEncryption{jose.A256GCM})
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err := encrypted.Decrypt([]byte(password))
	if err != nil || string(plaintext) != token {
		t.Fatal("correct account password did not recover the key")
	}
	if _, err := encrypted.Decrypt([]byte("Wrong1!")); err == nil {
		t.Fatal("wrong password decrypted key")
	}
	// Flip a ciphertext byte without breaking the encoding: authentication must fail.
	ciphertext, err := base64.RawURLEncoding.DecodeString(firstParts[3])
	if err != nil {
		t.Fatal(err)
	}
	ciphertext[0] ^= 1
	firstParts[3] = base64.RawURLEncoding.EncodeToString(ciphertext)
	tampered, err := jose.ParseEncrypted(strings.Join(firstParts, "."), []jose.KeyAlgorithm{jose.PBES2_HS512_A256KW}, []jose.ContentEncryption{jose.A256GCM})
	if err == nil {
		if _, err := tampered.Decrypt([]byte(password)); err == nil {
			t.Fatal("tampered key decrypted successfully")
		}
	}
}
