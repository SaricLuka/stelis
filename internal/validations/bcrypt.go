package validations

import (
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

// Match the bcrypt variants and encoding accepted by the users table.
var bcryptHashPattern = regexp.MustCompile(`^\$2[aby]\$(0[4-9]|[12][0-9]|3[01])\$[./A-Za-z0-9]{53}$`)

func init() {
	registerField("bcrypthash", BcryptHash)
}

func BcryptHash(value string) []string {
	_, err := bcrypt.Cost([]byte(value))
	if err != nil || !bcryptHashPattern.MatchString(value) {
		return []string{"Password must be a valid 60-character bcrypt hash ($2a$, $2b$, or $2y$)."}
	}
	return nil
}
