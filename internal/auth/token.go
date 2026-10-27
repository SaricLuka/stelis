package auth

import (
	"crypto/rand"
	"crypto/sha256"
)

func generateToken() (token string, hash [32]byte) {
	token = rand.Text()
	hash = sha256.Sum256([]byte(token))

	return token, hash
}
