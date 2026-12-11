package chat

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/envfile"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/config"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresChatOwnershipAndTurns(t *testing.T) {
	if os.Getenv("STELIS_TEST_DATABASE") != "1" {
		t.Skip("set STELIS_TEST_DATABASE=1 after running database setup")
	}
	if err := envfile.Load("../../../.env"); err != nil {
		t.Fatal(err)
	}
	settings, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	databaseURL := url.URL{Scheme: "postgres", User: url.UserPassword(settings.Database.User, settings.Database.Password), Host: net.JoinHostPort(settings.Database.Host, strconv.Itoa(settings.Database.Port)), Path: "/" + settings.Database.Name}
	query := databaseURL.Query()
	query.Set("sslmode", settings.Database.SSLMode)
	databaseURL.RawQuery = query.Encode()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := pgxpool.New(ctx, databaseURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, time.Hour)
	username := "chat_" + uuid.NewString()[:20]
	if err := authService.Register(ctx, contracts.Credentials{Username: username, Password: "Database1!"}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.Exec(cleanup, `DELETE FROM public.users WHERE username=$1`, username); err != nil {
			t.Error(err)
		}
	}()
	user, err := authRepo.GetUserByUsername(ctx, username)
	if err != nil {
		t.Fatal(err)
	}
	connections := apiconnection.NewRepository(db)
	catalog, err := connections.ListProviders(ctx)
	if err != nil || len(catalog) == 0 {
		t.Fatal("provider catalog missing", err)
	}
	connectionService := apiconnection.NewService(connections, authService)
	connection, err := connectionService.Create(ctx, models.Principal{UserID: user.ID}, contracts.ConnectionSettings{Name: "Chat test", ProviderID: catalog[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	input := contracts.ChatSettings{ChatTarget: contracts.ChatTarget{ConnectionID: connection.ID, Model: "example"}, Title: "Test"}
	if _, err := repo.Create(ctx, user.ID+1, input); !errors.Is(err, ErrNotFound) {
		t.Fatal("created chat with another user's connection", err)
	}
	chat, err := repo.Create(ctx, user.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if chat.CreatedAt.IsZero() || chat.UpdatedAt.IsZero() {
		t.Fatal("chat timestamps missing")
	}
	if _, err := repo.Get(ctx, user.ID+1, chat.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("another user could read chat")
	}
	if _, err := repo.Messages(ctx, user.ID+1, chat.ID, 0, 100); !errors.Is(err, ErrNotFound) {
		t.Fatal("another user could read messages")
	}
	if err := repo.Delete(ctx, user.ID+1, chat.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("another user could delete chat")
	}
	forged := chat
	forged.UserID++
	if _, err := repo.SaveTurn(ctx, forged, "private", "reply"); !errors.Is(err, ErrNotFound) {
		t.Fatal("another user could save a turn", err)
	}
	messages, err := repo.SaveTurn(ctx, chat, "Hello", "Answer")
	if err != nil || len(messages) != 2 {
		t.Fatal("turn not saved", err)
	}
	if messages[0].Role != "user" || messages[1].Role != "assistant" || messages[0].ID >= messages[1].ID || messages[0].CreatedAt.IsZero() || messages[1].UpdatedAt.IsZero() {
		t.Fatal("incorrect saved messages")
	}
	if _, err := repo.SaveTurn(ctx, chat, "stale", "stale"); !errors.Is(err, ErrConflict) {
		t.Fatal("concurrent turn overwrote history", err)
	}
	history, err := repo.Messages(ctx, user.ID, chat.ID, messages[0].ID, 1)
	if err != nil || len(history) != 1 || history[0].Content != "Answer" {
		t.Fatal("message pagination incorrect", err)
	}
	current, err := repo.Get(ctx, user.ID, chat.ID)
	if err != nil || current.Revision != 1 {
		t.Fatal("revision not advanced", err)
	}
	if _, err := repo.SaveTurn(ctx, current, "must roll back", "\x00"); err == nil {
		t.Fatal("invalid DB insert should fail")
	}
	history, err = repo.Messages(ctx, user.ID, chat.ID, 0, 100)
	if err != nil || len(history) != 2 {
		t.Fatal("failed turn persisted a partial message", err)
	}
	chats, err := repo.List(ctx, user.ID, 0, 1)
	if err != nil || len(chats) != 1 || chats[0].ID != chat.ID {
		t.Fatal("chat listing incorrect", err)
	}
	if _, err := repo.SaveTurn(ctx, current, "Context test", strings.Repeat("x", 128001)); err != nil {
		t.Fatal(err)
	}
	history, err = repo.History(ctx, user.ID, chat.ID)
	if err != nil || len(history) != 4 || len(history[3].Content) != 128001 {
		t.Fatal("complete history not loaded", err)
	}
	if err := repo.Delete(ctx, user.ID, chat.ID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM public.chat_message WHERE chat_id=$1`, chat.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("chat deletion did not cascade", err)
	}
	second, err := repo.Create(ctx, user.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if err := connections.Delete(ctx, user.ID, connection.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Get(ctx, user.ID, second.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("connection deletion left orphaned chat")
	}
}
