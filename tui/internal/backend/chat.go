package backend

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
)

const chatPageSize = 50
const messagePageSize = 100

// Give the server time to return after its 60-second provider deadline.
const providerRequestTimeout = 65 * time.Second

// ErrModelUnavailable means the provider's current model list excludes the requested model.
var ErrModelUnavailable = errors.New("the selected model is no longer available")

func (c Client) CreateChat(ctx context.Context, token string, input contracts.ChatSettings) (models.Chat, error) {
	var chats contracts.Chats
	if err := c.postJSON(ctx, requestTimeout, "/chats", token, input, http.StatusCreated, &chats); err != nil {
		return models.Chat{}, err
	}
	if len(chats) != 1 || chats[0].ID <= 0 {
		return models.Chat{}, errors.New("the server returned an invalid chat")
	}
	return chats[0], nil
}

func (c Client) ListMessages(ctx context.Context, token string, chatID int64) (contracts.Messages, error) {
	var messages contracts.Messages
	var after int64
	for {
		var page contracts.Messages
		path := fmt.Sprintf("/chats/%d/messages?limit=%d&after=%d", chatID, messagePageSize, after)
		if err := c.request(ctx, http.MethodGet, path, token, http.StatusOK, &page); err != nil {
			return nil, err
		}
		messages = append(messages, page...)
		if len(page) < messagePageSize {
			return messages, nil
		}
		nextAfter := page[len(page)-1].ID
		if nextAfter <= after {
			return nil, errors.New("the server returned an invalid message cursor")
		}
		after = nextAfter
	}
}

func (c Client) SendMessage(ctx context.Context, token string, chatID int64, input contracts.NewMessage) (contracts.Messages, error) {
	var messages contracts.Messages
	path := fmt.Sprintf("/chats/%d/messages", chatID)
	err := c.postJSON(ctx, providerRequestTimeout, path, token, input, http.StatusCreated, &messages)
	if statusErr, ok := errors.AsType[responseStatusError](err); ok && statusErr.status == http.StatusUnprocessableEntity &&
		statusErr.problemType == contracts.ModelUnavailableProblem {
		return nil, ErrModelUnavailable
	}
	return messages, err
}

func (c Client) ListModels(ctx context.Context, token string, connectionID int64) (contracts.AIModels, error) {
	var available contracts.AIModels
	path := fmt.Sprintf("/chats/connections/%d/models", connectionID)
	err := c.requestWithTimeout(ctx, providerRequestTimeout, http.MethodGet, path, token, nil, http.StatusOK, &available)
	return available, err
}

func (c Client) ListChats(ctx context.Context, token string) (contracts.Chats, error) {
	path := fmt.Sprintf("/chats?limit=%d", chatPageSize)
	var chats contracts.Chats
	var before int64
	for {
		var page contracts.Chats
		if err := c.request(ctx, http.MethodGet, path, token, http.StatusOK, &page); err != nil {
			return nil, err
		}
		chats = append(chats, page...)
		if len(page) < chatPageSize {
			return chats, nil
		}
		nextBefore := page[len(page)-1].ID
		// The API returns descending IDs. Require each cursor to move so pagination can finish.
		if nextBefore <= 0 || (before != 0 && nextBefore >= before) {
			return nil, errors.New("the server returned an invalid chat cursor")
		}
		before = nextBefore
		path = fmt.Sprintf("/chats?limit=%d&before=%d", chatPageSize, before)
	}
}

func (c Client) DeleteChat(ctx context.Context, token string, id int64) error {
	err := c.request(ctx, http.MethodDelete, fmt.Sprintf("/chats/%d", id), token, http.StatusNoContent, nil)
	// A chat removed by another session is already gone from this account.
	if status, ok := errors.AsType[responseStatusError](err); ok && status.status == http.StatusNotFound {
		return nil
	}
	return err
}
