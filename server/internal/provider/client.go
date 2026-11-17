// Package provider adapts runtime text generation and model catalogs.
package provider

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
)

var ErrUpstream = errors.New("AI provider request failed")

// Client dispatches each request to the provider's selected API protocol.
type Client struct{ protocols map[string]Protocol }

func NewClient() *Client {
	httpTransport := &transport{http: &http.Client{
		Timeout:       60 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	return &Client{protocols: map[string]Protocol{
		models.ProtocolOpenAI:    &openAIProtocol{transport: httpTransport},
		models.ProtocolAnthropic: &anthropicProtocol{transport: httpTransport},
		models.ProtocolGemini:    &geminiProtocol{transport: httpTransport},
	}}
}

func (c *Client) Reply(ctx context.Context, connection apiconnection.RuntimeConnection, model string, history []models.Message) (string, error) {
	protocol, ok := c.protocols[connection.Protocol]
	if !ok {
		return "", ErrUpstream
	}
	reply, err := protocol.Reply(ctx, connection, model, history)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(reply) == "" || strings.ContainsRune(reply, '\x00') {
		return "", ErrUpstream
	}
	return reply, nil
}

func (c *Client) Models(ctx context.Context, connection apiconnection.RuntimeConnection) (contracts.AIModels, error) {
	protocol, ok := c.protocols[connection.Protocol]
	if !ok {
		return nil, ErrUpstream
	}
	return protocol.Models(ctx, connection)
}
