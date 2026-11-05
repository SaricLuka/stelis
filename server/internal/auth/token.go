package auth

import (
	"crypto/rand"
	"crypto/sha256"
)

func generateToken() (token string, hash []byte) {
	token = rand.Text()
	set := sha256.Sum256([]byte(token))
	hash = set[:]

	return token, hash
}
