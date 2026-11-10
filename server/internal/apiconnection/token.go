package apiconnection

import (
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
