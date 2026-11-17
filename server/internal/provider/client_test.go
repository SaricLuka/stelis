package provider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
)

func TestProviderProtocols(t *testing.T) {
	for _, test := range []struct{ protocolName, path, header, headerValue, reply, models string }{
		{models.ProtocolOpenAI, "/chat/completions", "Authorization", "Bearer private-key", `{"choices":[{"message":{"role":"assistant","content":"Answer"}}]}`, `{"data":[{"id":"example"}]}`},
		{models.ProtocolAnthropic, "/messages", "x-api-key", "private-key", `{"content":[{"type":"text","text":"Answer"}]}`, `{"data":[{"id":"example","display_name":"Example"}],"has_more":false}`},
		{models.ProtocolGemini, "/models/example:generateContent", "x-goog-api-key", "private-key", `{"candidates":[{"content":{"parts":[{"text":"private thought","thought":true},{"text":"Answer"}]}}]}`, `{"models":[{"name":"models/example","displayName":"Example","supportedGenerationMethods":["generateContent"]},{"name":"models/embed","supportedGenerationMethods":["embedContent"]}]}`},
	} {
		t.Run(test.protocolName, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get(test.header) != test.headerValue || strings.Contains(r.URL.RawQuery, "private-key") {
					t.Error("incorrect credential transport")
				}
				if r.Method == http.MethodGet {
					if r.URL.Path != "/models" {
						t.Error("incorrect catalog path")
					}
					w.Write([]byte(test.models))
					return
				}
				if r.URL.Path != test.path {
					t.Errorf("incorrect generation path %s", r.URL.Path)
				}
				var payload map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Error(err)
				}
				field := "messages"
				if test.protocolName == models.ProtocolGemini {
					field = "contents"
				}
				var messages []json.RawMessage
				if err := json.Unmarshal(payload[field], &messages); err != nil || len(messages) != 3 {
					t.Error("conversation history omitted")
				}
				w.Write([]byte(test.reply))
			}))
			defer server.Close()
			c := NewClient()
			connection := apiconnection.RuntimeConnection{Protocol: test.protocolName, BaseURL: server.URL, Token: "private-key"}
			reply, err := c.Reply(context.Background(), connection, "example", []models.Message{{Role: "user", Content: "One"}, {Role: "assistant", Content: "Two"}, {Role: "user", Content: "Three"}})
			if err != nil || reply != "Answer" {
				t.Fatalf("unexpected reply %q: %v", reply, err)
			}
			models, err := c.Models(context.Background(), connection)
			if err != nil || len(models) != 1 || models[0].ID != "example" {
				t.Fatalf("incorrect models: %v, %v", models, err)
			}
		})
	}
}

func TestProviderFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte("private-key and private prompt"))
	}))
	defer server.Close()
	c := NewClient()
	connection := apiconnection.RuntimeConnection{Protocol: models.ProtocolOpenAI, BaseURL: server.URL}
	_, err := c.Reply(context.Background(), connection, "example", []models.Message{{Role: "user", Content: "Hi"}})
	if !errors.Is(err, ErrUpstream) || strings.Contains(err.Error(), "private") {
		t.Fatal("upstream error leaked")
	}
}

func TestProviderDoesNotForwardKeysOnRedirect(t *testing.T) {
	forwarded := false
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { forwarded = true }))
	defer destination.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	defer source.Close()
	_, err := NewClient().Models(context.Background(), apiconnection.RuntimeConnection{Protocol: models.ProtocolOpenAI, BaseURL: source.URL, Token: "private-key"})
	if !errors.Is(err, ErrUpstream) || forwarded {
		t.Fatal("provider redirects must not forward credentials")
	}
}

func TestUnknownProtocolDoesNotSendRequests(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }))
	defer server.Close()
	client := NewClient()
	for _, protocolName := range []string{"", "unknown", "Anthropic", "Google Gemini"} {
		connection := apiconnection.RuntimeConnection{Protocol: protocolName, BaseURL: server.URL, Token: "private-key"}
		if _, err := client.Reply(context.Background(), connection, "example", []models.Message{{Role: "user", Content: "Hello"}}); !errors.Is(err, ErrUpstream) {
			t.Fatal("unsupported protocolName accepted for replies")
		}
		if _, err := client.Models(context.Background(), connection); !errors.Is(err, ErrUpstream) {
			t.Fatal("unsupported protocolName accepted for model listing")
		}
	}
	if calls != 0 {
		t.Fatal("unsupported protocolName sent provider requests")
	}
}

func TestProviderAcceptsLongConversation(t *testing.T) {
	text := strings.Repeat("x", 128001)
	reply := strings.Repeat("y", 4<<20)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Messages []textMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if len(input.Messages) != 1 || input.Messages[0].Content != text {
			t.Error("long message was truncated")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": textMessage{Role: "assistant", Content: reply}}}})
	}))
	defer server.Close()
	result, err := NewClient().Reply(context.Background(), apiconnection.RuntimeConnection{Protocol: models.ProtocolOpenAI, BaseURL: server.URL}, "example", []models.Message{{Role: "user", Content: text}})
	if err != nil || result != reply {
		t.Fatal("long conversation or reply was rejected", err)
	}
}

type stubProtocol struct {
	replyCalls, modelCalls int
	connection             apiconnection.RuntimeConnection
	model                  string
	history                []models.Message
}

func (p *stubProtocol) Reply(_ context.Context, connection apiconnection.RuntimeConnection, model string, history []models.Message) (string, error) {
	p.replyCalls++
	p.connection = connection
	p.model = model
	p.history = history
	return "Custom reply", nil
}

func (p *stubProtocol) Models(_ context.Context, connection apiconnection.RuntimeConnection) (contracts.AIModels, error) {
	p.modelCalls++
	p.connection = connection
	return contracts.AIModels{{ID: "custom-model", Name: "Custom model"}}, nil
}

func TestClientDispatchesThroughProtocolInterface(t *testing.T) {
	selected, unused := &stubProtocol{}, &stubProtocol{}
	client := &Client{protocols: map[string]Protocol{"selected": selected, "unused": unused}}
	connection := apiconnection.RuntimeConnection{Protocol: "selected", BaseURL: "https://custom.example/v1", Token: "private-key"}
	history := []models.Message{{Role: "user", Content: "Hello"}}
	reply, err := client.Reply(context.Background(), connection, "custom-model", history)
	if err != nil || reply != "Custom reply" || selected.model != "custom-model" || selected.connection != connection || len(selected.history) != 1 {
		t.Fatal("selected protocol did not receive reply request", err)
	}
	catalog, err := client.Models(context.Background(), connection)
	if err != nil || len(catalog) != 1 || catalog[0].ID != "custom-model" {
		t.Fatal("selected protocol did not receive models request", err)
	}
	if selected.replyCalls != 1 || selected.modelCalls != 1 || unused.replyCalls != 0 || unused.modelCalls != 0 {
		t.Fatal("request dispatched to incorrect protocol")
	}
}

func TestProtocolModelPagination(t *testing.T) {
	for _, protocolName := range []string{models.ProtocolAnthropic, models.ProtocolGemini} {
		t.Run(protocolName, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Path != "/models" {
					t.Error("incorrect model path")
				}
				if protocolName == models.ProtocolAnthropic {
					if calls == 1 {
						_, _ = w.Write([]byte(`{"data":[{"id":"first","display_name":"First"}],"has_more":true,"last_id":"cursor"}`))
						return
					}
					if r.URL.Query().Get("after_id") != "cursor" {
						t.Error("Anthropic cursor omitted")
					}
					_, _ = w.Write([]byte(`{"data":[{"id":"second","display_name":"Second"}],"has_more":false}`))
				} else {
					if calls == 1 {
						_, _ = w.Write([]byte(`{"models":[{"name":"models/first","displayName":"First","supportedGenerationMethods":["generateContent"]}],"nextPageToken":"cursor"}`))
						return
					}
					if r.URL.Query().Get("pageToken") != "cursor" {
						t.Error("Gemini cursor omitted")
					}
					_, _ = w.Write([]byte(`{"models":[{"name":"models/second","displayName":"Second","supportedGenerationMethods":["generateContent"]}]}`))
				}
			}))
			defer server.Close()
			catalog, err := NewClient().Models(context.Background(), apiconnection.RuntimeConnection{Protocol: protocolName, BaseURL: server.URL})
			if err != nil || calls != 2 || len(catalog) != 2 || catalog[0].ID != "first" || catalog[1].ID != "second" {
				t.Fatal("paginated model catalog incomplete", err)
			}
		})
	}
}
