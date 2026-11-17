package provider

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
)

// geminiProtocol implements Gemini generateContent and its paginated model catalog.
type geminiProtocol struct{ transport *transport }
type part struct {
	Text    string `json:"text"`
	Thought bool   `json:"thought,omitempty"`
}

type content struct {
	Role  string `json:"role,omitempty"`
	Parts []part `json:"parts"`
}

func (*geminiProtocol) headers(token string) http.Header {
	headers := make(http.Header)
	headers.Set("x-goog-api-key", token)
	return headers
}

func (p *geminiProtocol) Reply(ctx context.Context, connection apiconnection.RuntimeConnection, model string, history []models.Message) (string, error) {
	contents := make([]content, 0, len(history))
	for _, message := range history {
		role := message.Role
		if role == "assistant" {
			role = "model"
		}
		contents = append(contents, content{Role: role, Parts: []part{{Text: message.Content}}})
	}
	var output struct {
		Candidates []struct {
			Content content `json:"content"`
		} `json:"candidates"`
	}
	body := struct {
		Contents []content `json:"contents"`
	}{contents}
	if err := p.transport.request(ctx, connection.BaseURL, http.MethodPost, "/models/"+url.PathEscape(model)+":generateContent", p.headers(connection.Token), body, &output); err != nil {
		return "", err
	}
	if len(output.Candidates) == 0 {
		return "", ErrUpstream
	}
	var reply strings.Builder
	for _, part := range output.Candidates[0].Content.Parts {
		if !part.Thought {
			reply.WriteString(part.Text)
		}
	}
	return reply.String(), nil
}

func (p *geminiProtocol) Models(ctx context.Context, connection apiconnection.RuntimeConnection) (contracts.AIModels, error) {
	result := contracts.AIModels{}
	next := ""
	for range 100 {
		path := "/models?pageSize=1000"
		if next != "" {
			path += "&pageToken=" + url.QueryEscape(next)
		}
		var output struct {
			Models []struct {
				Name        string   `json:"name"`
				DisplayName string   `json:"displayName"`
				Methods     []string `json:"supportedGenerationMethods"`
			} `json:"models"`
			Next string `json:"nextPageToken"`
		}
		if err := p.transport.request(ctx, connection.BaseURL, http.MethodGet, path, p.headers(connection.Token), nil, &output); err != nil {
			return nil, err
		}
		for _, model := range output.Models {
			if slices.Contains(model.Methods, "generateContent") {
				result = append(result, contracts.AIModel{ID: strings.TrimPrefix(model.Name, "models/"), Name: model.DisplayName})
			}
		}
		if output.Next == "" {
			return result, nil
		}
		next = output.Next
	}
	return nil, ErrUpstream
}
