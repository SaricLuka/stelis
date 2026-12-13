package chat

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/provider"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
)

type fakeRepository struct {
	err      error
	saveErr  error
	user, id int64
	saves    int
	history  contracts.Messages
}

func (r *fakeRepository) Get(_ context.Context, user, id int64) (models.Chat, error) {
	r.user, r.id = user, id
	return models.Chat{ID: id, UserID: user, ConnectionID: 12, Model: "example", Revision: 2}, r.err
}

func (r *fakeRepository) Create(ctx context.Context, user int64, _ contracts.ChatSettings) (models.Chat, error) {
	return r.Get(ctx, user, 1)
}

func (r *fakeRepository) List(_ context.Context, user, _ int64, _ int) (contracts.Chats, error) {
	r.user = user
	return contracts.Chats{}, r.err
}

func (r *fakeRepository) Delete(ctx context.Context, user, id int64) error {
	_, err := r.Get(ctx, user, id)
	return err
}

func (r *fakeRepository) Messages(ctx context.Context, user, id, _ int64, _ int) (contracts.Messages, error) {
	_, err := r.Get(ctx, user, id)
	if r.history == nil {
		return contracts.Messages{}, err
	}
	return r.history, err
}

func (r *fakeRepository) SaveTurn(_ context.Context, chat models.Chat, user, assistant string) (contracts.Messages, error) {
	r.saves++
	if chat.UserID != 42 || chat.ID != 1 || chat.Revision != 2 {
		panic("incorrect chat used for persistence")
	}
	return contracts.Messages{{Role: "user", Content: user}, {Role: "assistant", Content: assistant}}, r.saveErr
}

type fakeResolver struct {
	err      error
	user, id int64
}

func (r *fakeResolver) Resolve(_ context.Context, p models.Principal, id int64) (apiconnection.RuntimeConnection, error) {
	r.user, r.id = p.UserID, id
	return apiconnection.RuntimeConnection{}, r.err
}

type fakeAI struct {
	replyErr, modelsErr     error
	replyCalls, modelsCalls int
	available               contracts.AIModels
	history                 []models.Message
	model                   string
}

func (a *fakeAI) Reply(_ context.Context, _ apiconnection.RuntimeConnection, model string, history []models.Message) (string, error) {
	a.replyCalls++
	a.history = history
	a.model = model
	return "Answer", a.replyErr
}

func (a *fakeAI) Models(context.Context, apiconnection.RuntimeConnection) (contracts.AIModels, error) {
	a.modelsCalls++
	return a.available, a.modelsErr
}

func TestChatHTTP(t *testing.T) {
	for _, test := range []struct {
		name, method, path, body                          string
		repoErr, resolveErr, replyErr, modelsErr, saveErr error
		status, replyCalls, modelsCalls, saves            int
		connection                                        int64
		model, errorDetail                                string
		available                                         contracts.AIModels
	}{
		{name: "list", method: "GET", path: "/chats", status: 200},
		{name: "create", method: "POST", path: "/chats", body: `{"connectionId":12,"model":"example"}`, status: 201},
		{name: "unowned connection", method: "POST", path: "/chats", body: `{"connectionId":12,"model":"example"}`, repoErr: ErrNotFound, status: 404},
		{name: "messages", method: "GET", path: "/chats/1/messages", status: 200},
		{name: "delete", method: "DELETE", path: "/chats/1", status: 204},
		{name: "unowned delete", method: "DELETE", path: "/chats/1", repoErr: ErrNotFound, status: 404},
		{name: "unowned messages", method: "GET", path: "/chats/1/messages", repoErr: ErrNotFound, status: 404},
		{name: "send", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello"}`, status: 201, modelsCalls: 1, replyCalls: 1, saves: 1, model: "example"},
		{name: "switch provider and model", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello","target":{"connectionId":27,"model":"other/model"}}`, status: 201, modelsCalls: 1, replyCalls: 1, saves: 1, connection: 27, model: "other/model"},
		{name: "saved model removed", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello"}`, available: contracts.AIModels{}, status: 422, modelsCalls: 1, errorDetail: "The selected model is no longer available"},
		{name: "override model removed", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello","target":{"connectionId":27,"model":"removed"}}`, status: 422, modelsCalls: 1, connection: 27, errorDetail: "The selected model is no longer available"},
		{name: "unowned target", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello","target":{"connectionId":27,"model":"other/model"}}`, resolveErr: apiconnection.ErrNotFound, status: 404, connection: 27},
		{name: "incomplete target", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello","target":{"connectionId":27}}`, status: 422},
		{name: "unowned send", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello"}`, repoErr: ErrNotFound, status: 404},
		{name: "locked", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello"}`, resolveErr: apiconnection.ErrLoginRequired, status: 401},
		{name: "model list failure", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello"}`, modelsErr: provider.ErrUpstream, status: 502, modelsCalls: 1},
		{name: "upstream failure", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello"}`, replyErr: provider.ErrUpstream, status: 502, modelsCalls: 1, replyCalls: 1},
		{name: "concurrent send", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello"}`, saveErr: ErrConflict, status: 409, modelsCalls: 1, replyCalls: 1, saves: 1},
		{name: "blank message", method: "POST", path: "/chats/1/messages", body: `{"content":" "}`, status: 422},
		{name: "role injection", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello","role":"system"}`, status: 422},
		{name: "invalid id", method: "GET", path: "/chats/0/messages", status: 422},
		{name: "invalid pagination", method: "GET", path: "/chats?limit=1000", status: 422},
		{name: "models", method: "GET", path: "/chats/connections/12/models", status: 200, modelsCalls: 1},
		{name: "unowned models", method: "GET", path: "/chats/connections/12/models", resolveErr: apiconnection.ErrNotFound, status: 404},
		{name: "changed credential", method: "POST", path: "/chats/1/messages", body: `{"content":"Hello"}`, resolveErr: apiconnection.ErrCredential, status: 409},
		{name: "locked models", method: "GET", path: "/chats/connections/12/models", resolveErr: apiconnection.ErrLoginRequired, status: 401},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &fakeRepository{err: test.repoErr, saveErr: test.saveErr}
			resolver := &fakeResolver{err: test.resolveErr}
			available := test.available
			if available == nil {
				available = contracts.AIModels{{ID: "example"}, {ID: "other/model"}}
			}
			ai := &fakeAI{replyErr: test.replyErr, modelsErr: test.modelsErr, available: available}
			s := &Service{repository: repo, connections: resolver, ai: ai}
			mux := http.NewServeMux()
			config := huma.DefaultConfig("Test", "test")
			config.CreateHooks = nil
			api := humago.New(mux, config)
			RegisterRoutes(api, s)
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			request = request.WithContext(auth.WithPrincipal(request.Context(), models.Principal{UserID: 42, SessionID: 7, Role: "admin"}))
			output := httptest.NewRecorder()
			mux.ServeHTTP(output, request)
			if output.Code != test.status {
				t.Fatalf("got %d: %s", output.Code, output.Body.String())
			}
			if test.errorDetail != "" && (!strings.Contains(output.Body.String(), test.errorDetail) ||
				!strings.Contains(output.Body.String(), contracts.ModelUnavailableProblem)) {
				t.Fatalf("expected a model-unavailable problem with detail %q, got %s", test.errorDetail, output.Body.String())
			}
			if ai.modelsCalls != test.modelsCalls || ai.replyCalls != test.replyCalls || repo.saves != test.saves {
				t.Fatalf("unexpected calls: models=%d, reply=%d, saves=%d", ai.modelsCalls, ai.replyCalls, repo.saves)
			}
			if repo.user != 0 && repo.user != 42 {
				t.Fatal("owner not forwarded")
			}
			connection := test.connection
			if connection == 0 {
				connection = 12
			}
			if resolver.user != 0 && (resolver.user != 42 || resolver.id != connection) {
				t.Fatal("connection ownership not forwarded")
			}
			if test.model != "" && ai.model != test.model {
				t.Fatalf("sent to model %q, want %q", ai.model, test.model)
			}
			if test.name == "send" && (len(ai.history) != 1 || ai.history[0].Role != "user" || ai.history[0].Content != "Hello") {
				t.Fatal("wrong prompt")
			}
		})
	}
}

func TestSendIncludesSavedHistory(t *testing.T) {
	repo := &fakeRepository{history: contracts.Messages{{Role: "user", Content: "Earlier"}, {Role: "assistant", Content: "Previous reply"}}}
	ai := &fakeAI{available: contracts.AIModels{{ID: "example"}}}
	s := &Service{repository: repo, connections: &fakeResolver{}, ai: ai}
	if _, err := s.Send(context.Background(), models.Principal{UserID: 42}, 1, contracts.NewMessage{Content: "Follow up"}); err != nil {
		t.Fatal(err)
	}
	if len(ai.history) != 3 || ai.history[0].Content != "Earlier" || ai.history[2].Content != "Follow up" {
		t.Fatal("saved context missing")
	}
	repo.history = make(contracts.Messages, 1001)
	if _, err := s.Send(context.Background(), models.Principal{UserID: 42}, 1, contracts.NewMessage{Content: "Follow up"}); err != nil {
		t.Fatal(err)
	}
	if len(ai.history) != 1002 {
		t.Fatal("long history was truncated")
	}
	if ai.modelsCalls != 2 {
		t.Fatal("expected a fresh model list for each send")
	}
}

func (r *fakeRepository) History(ctx context.Context, user, id int64) (contracts.Messages, error) {
	return r.Messages(ctx, user, id, 0, 0)
}
