package apiconnection

import (
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/go-jose/go-jose/v4"
)

const tokenEncryptionIterations = 210000

// Each call creates a fresh encrypter so its salt, content key, and nonce are random.
// Compact JWE carries the algorithms, PBKDF2 settings, salt, nonce, and auth tag.
func encryptToken(token, password string) (string, error) {
	encrypter, err := jose.NewEncrypter(jose.A256GCM, jose.Recipient{
		Algorithm:  jose.PBES2_HS512_A256KW,
		Key:        []byte(password),
		PBES2Count: tokenEncryptionIterations,
	}, nil)
	if err != nil {
		return "", serror.New("initialize API key encryption", err)
	}
	encrypted, err := encrypter.Encrypt([]byte(token))
	if err != nil {
		return "", serror.New("encrypt API key", err)
	}
	encoded, err := encrypted.CompactSerialize()
	if err != nil {
		return "", serror.New("encode encrypted API key", err)
	}
	return encoded, nil
}

// Reject unsupported algorithms and KDF parameters before attempting decryption.
func decryptToken(encoded, password string) (string, error) {
	parts := strings.Split(encoded, ".")
	if len(parts) != 5 {
		return "", ErrCredential
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", ErrCredential
	}
	var header struct {
		Algorithm  string `json:"alg"`
		Encryption string `json:"enc"`
		Count      int    `json:"p2c"`
		Salt       string `json:"p2s"`
	}
	if json.Unmarshal(raw, &header) != nil || header.Algorithm != string(jose.PBES2_HS512_A256KW) || header.Encryption != string(jose.A256GCM) || header.Count != tokenEncryptionIterations {
		return "", ErrCredential
	}
	salt, err := base64.RawURLEncoding.DecodeString(header.Salt)
	if err != nil || len(salt) != 16 {
		return "", ErrCredential
	}
	encrypted, err := jose.ParseEncrypted(encoded, []jose.KeyAlgorithm{jose.PBES2_HS512_A256KW}, []jose.ContentEncryption{jose.A256GCM})
	if err != nil {
		return "", ErrCredential
	}
	plaintext, err := encrypted.Decrypt([]byte(password))
	if err != nil {
		return "", ErrCredential
	}
	defer clear(plaintext)
	return string(plaintext), nil
}
