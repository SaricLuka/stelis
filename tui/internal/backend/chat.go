package backend

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/SaricLuka/stelis/internal/contracts"
)

const chatPageSize = 50

func (c Client) ListChats(ctx context.Context, token string) (contracts.Chats, error) {
	path := fmt.Sprintf("/chats?limit=%d", chatPageSize)
	var chats contracts.Chats
	var before int64
	for {
		var page contracts.Chats
		if err := c.request(ctx, http.MethodGet, path, token, nil, http.StatusOK, &page); err != nil {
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
