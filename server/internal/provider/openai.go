package provider

import (
	"context"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
)

// openAIProtocol implements the OpenAI-compatible Chat Completions format.
type openAIProtocol struct{ transport *transport }

func (*openAIProtocol) headers(token string) http.Header {
	headers := make(http.Header)
	if token != "" {
		headers.Set("Authorization", "Bearer "+token)
	}
	return headers
}

func (p *openAIProtocol) Reply(ctx context.Context, connection apiconnection.RuntimeConnection, model string, history []models.Message) (string, error) {
	var output struct {
		Choices []struct {
			Message textMessage `json:"message"`
		} `json:"choices"`
	}
	body := struct {
		Model    string        `json:"model"`
		Messages []textMessage `json:"messages"`
	}{model, textMessages(history)}
	if err := p.transport.request(ctx, connection.BaseURL, http.MethodPost, "/chat/completions", p.headers(connection.Token), body, &output); err != nil {
		return "", err
	}
	if len(output.Choices) == 0 {
		return "", ErrUpstream
	}
	return output.Choices[0].Message.Content, nil
}

func (p *openAIProtocol) Models(ctx context.Context, connection apiconnection.RuntimeConnection) (contracts.AIModels, error) {
	var output struct {
		Data []struct {
			ID   string `json:"id"`
			Name string `json:"display_name"`
		} `json:"data"`
	}
	if err := p.transport.request(ctx, connection.BaseURL, http.MethodGet, "/models", p.headers(connection.Token), nil, &output); err != nil {
		return nil, err
	}
	result := contracts.AIModels{}
	for _, model := range output.Data {
		name := model.Name
		if name == "" {
			name = model.ID
		}
		result = append(result, contracts.AIModel{ID: model.ID, Name: name})
	}
	return result, nil
}
