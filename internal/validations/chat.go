package validations

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var modelIdentifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]{0,199}$`)

func init() {
	registerField("chatmodel", ChatModel)
	registerField("chattitle", ChatTitle)
	registerField("chatmessage", ChatMessage)
}

func ChatModel(value string) []string {
	if !modelIdentifier.MatchString(value) {
		return []string{"Model must contain 1–200 ASCII letters, digits, dots, underscores, colons, slashes or hyphens; start with a letter or digit."}
	}
	return nil
}
func ChatTitle(value string) []string {
	if utf8.RuneCountInString(value) > 200 || strings.ContainsRune(value, '\x00') {
		return []string{"Title must contain at most 200 characters and no null characters."}
	}
	return nil
}
func ChatMessage(value string) []string {
	if strings.TrimSpace(value) == "" || strings.ContainsRune(value, '\x00') {
		return []string{"Message must be nonblank and contain no null characters."}
	}
	return nil
}
