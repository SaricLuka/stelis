package validations

import "testing"

func TestProviderRules(t *testing.T) {
	for _, value := range []string{"https://api.example.com/v1", "http://localhost:8080/v1"} {
		if messages := ProviderURL(value); len(messages) != 0 {
			t.Errorf("valid URL %q: %v", value, messages)
		}
	}
	for _, value := range []string{"", "/v1", "ftp://example.com", "https://", "https://user:pass@example.com", "https://example.com?q=1", "https://example.com?", "https://example.com#", "https://example.com/#part", "https://exa mple.com", "https://example.com/\x00"} {
		if len(ProviderURL(value)) == 0 {
			t.Errorf("accepted invalid URL %q", value)
		}
	}
	for _, value := range []string{"", " \t", "bad\x00name"} {
		if len(ProviderName(value)) == 0 {
			t.Errorf("accepted invalid name %q", value)
		}
	}
	if len(ProviderName("Local Provider")) != 0 {
		t.Fatal("rejected provider name")
	}
}
