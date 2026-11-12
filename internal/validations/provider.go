package validations

import (
	"net/url"
	"strings"
)

func init() {
	registerField("providername", ProviderName)
	registerField("providerurl", ProviderURL)
}

func ProviderName(value string) []string {
	if strings.TrimSpace(value) == "" || strings.ContainsRune(value, '\x00') {
		return []string{"Provider name must be nonblank and contain no null characters."}
	}
	return nil
}

func ProviderURL(value string) []string {
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || strings.Contains(value, "#") {
		return []string{"Provider URL must be an absolute HTTP or HTTPS URL with a host and without credentials, query parameters, or a fragment."}
	}
	return nil
}
