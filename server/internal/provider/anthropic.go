package provider

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
)

// anthropicProtocol implements Anthropic Messages and its paginated model catalog.
type anthropicProtocol struct{ transport *transport }

func (*anthropicProtocol) headers(token string) http.Header {
	headers := make(http.Header)
	headers.Set("x-api-key", token)
	headers.Set("anthropic-version", "2023-06-01")
	return headers
}

func (p *anthropicProtocol) Reply(ctx context.Context, connection apiconnection.RuntimeConnection, model string, history []models.Message) (string, error) {
	var output struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	body := struct {
		Model     string        `json:"model"`
		MaxTokens int           `json:"max_tokens"`
		Messages  []textMessage `json:"messages"`
	}{model, 4096, textMessages(history)}
	if err := p.transport.request(ctx, connection.BaseURL, http.MethodPost, "/messages", p.headers(connection.Token), body, &output); err != nil {
		return "", err
	}
	var reply strings.Builder
	for _, block := range output.Content {
		if block.Type == "text" {
			reply.WriteString(block.Text)
		}
	}
	return reply.String(), nil
}

func (p *anthropicProtocol) Models(ctx context.Context, connection apiconnection.RuntimeConnection) (contracts.AIModels, error) {
	result := contracts.AIModels{}
	next := ""
	for range 100 {
		path := "/models?limit=1000"
		if next != "" {
			path += "&after_id=" + url.QueryEscape(next)
		}
		var output struct {
			Data []struct {
				ID   string `json:"id"`
				Name string `json:"display_name"`
			} `json:"data"`
			HasMore bool   `json:"has_more"`
			LastID  string `json:"last_id"`
		}
		if err := p.transport.request(ctx, connection.BaseURL, http.MethodGet, path, p.headers(connection.Token), nil, &output); err != nil {
			return nil, err
		}
		for _, model := range output.Data {
			name := model.Name
			if name == "" {
				name = model.ID
			}
			result = append(result, contracts.AIModel{ID: model.ID, Name: name})
		}
		if !output.HasMore {
			return result, nil
		}
		if output.LastID == "" {
			return nil, ErrUpstream
		}
		next = output.LastID
	}
	return nil, ErrUpstream
}
