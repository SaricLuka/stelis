package auth

import (
	"crypto/rand"
	"crypto/sha256"
)

func generateToken() (string, []byte) {
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	return token, hash[:]
}
