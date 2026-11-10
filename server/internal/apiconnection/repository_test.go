package apiconnection

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/envfile"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/config"
	"github.com/go-jose/go-jose/v4"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Opt in against an initialized development database; temporary rows are cleaned up.
func TestPostgresConnectionLifecycle(t *testing.T) {
	if os.Getenv("STELIS_TEST_DATABASE") != "1" {
		t.Skip("set STELIS_TEST_DATABASE=1 to test against PostgreSQL using .env")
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
	repository := NewRepository(db)
	providers, err := repository.ListProviders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(providers) < 2 {
		t.Fatal("initialize at least two provider presets before running this test")
	}
	authRepository := auth.NewRepository(db)
	authService := auth.NewService(authRepository, time.Hour)
	service := NewService(repository, authService)
	username, password := "crud_"+uuid.NewString()[:20], "Database1!"
	if err := authService.Register(ctx, contracts.Credentials{Username: username, Password: password}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		if _, err := db.Exec(cleanupCtx, `DELETE FROM public.users WHERE username = $1`, username); err != nil {
			t.Error("failed to clean up test user")
		}
	}()
	user, err := authRepository.GetUserByUsername(ctx, username)
	if err != nil {
		t.Fatal(err)
	}
	if user.CreatedAt.IsZero() || user.UpdatedAt.IsZero() {
		t.Fatal("user timestamps missing")
	}
	key := "sk-integration-test-key"
	settingsInput := contracts.ConnectionSettings{Name: "Integration", ProviderID: providers[0].ID, Token: &key, Password: password}
	connection, err := service.Create(ctx, user.ID, settingsInput)
	if err != nil {
		t.Fatal(err)
	}
	if !connection.HasToken || connection.TokenEncrypted != nil || connection.CreatedAt.IsZero() || connection.UpdatedAt.IsZero() {
		t.Fatal("incorrect connection metadata or exposed stored credential")
	}
	var originalCiphertext string
	if err := db.QueryRow(ctx, `SELECT token_encrypted FROM public.api WHERE id = $1`, connection.ID).Scan(&originalCiphertext); err != nil {
		t.Fatal(err)
	}
	encrypted, err := jose.ParseEncrypted(originalCiphertext, []jose.KeyAlgorithm{jose.PBES2_HS512_A256KW}, []jose.ContentEncryption{jose.A256GCM})
	if err != nil {
		t.Fatal("stored credential is not supported JWE")
	}
	plaintext, err := encrypted.Decrypt([]byte(password))
	if err != nil || string(plaintext) != key {
		t.Fatal("stored credential did not round trip")
	}
	if _, err := service.Get(ctx, user.ID+1, connection.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("another owner could read connection")
	}
	settingsInput.Token, settingsInput.Password = nil, ""
	settingsInput.Name = "Renamed"
	if _, err := service.Update(ctx, user.ID+1, connection.ID, settingsInput); !errors.Is(err, ErrNotFound) {
		t.Fatal("another owner could update connection")
	}
	connection, err = service.Update(ctx, user.ID, connection.ID, settingsInput)
	if err != nil {
		t.Fatal(err)
	}
	if !connection.HasToken || connection.Name != "Renamed" {
		t.Fatal("metadata update did not preserve key")
	}
	var preservedCiphertext string
	if err := db.QueryRow(ctx, `SELECT token_encrypted FROM public.api WHERE id = $1`, connection.ID).Scan(&preservedCiphertext); err != nil {
		t.Fatal(err)
	}
	if preservedCiphertext != originalCiphertext {
		t.Fatal("metadata update changed stored credential")
	}
	replacementKey := "replacement-key"
	settingsInput.Token, settingsInput.Password = &replacementKey, password
	connection, err = service.Update(ctx, user.ID, connection.ID, settingsInput)
	if err != nil {
		t.Fatal(err)
	}
	var replacementCiphertext string
	if err := db.QueryRow(ctx, `SELECT token_encrypted FROM public.api WHERE id = $1`, connection.ID).Scan(&replacementCiphertext); err != nil {
		t.Fatal(err)
	}
	replacement, err := jose.ParseEncrypted(replacementCiphertext, []jose.KeyAlgorithm{jose.PBES2_HS512_A256KW}, []jose.ContentEncryption{jose.A256GCM})
	if err != nil {
		t.Fatal(err)
	}
	plaintext, err = replacement.Decrypt([]byte(password))
	if err != nil || string(plaintext) != replacementKey {
		t.Fatal("replacement credential was not stored correctly")
	}
	settingsInput.Token, settingsInput.Password = nil, ""
	settingsInput.ProviderID = providers[1].ID
	connection, err = service.Update(ctx, user.ID, connection.ID, settingsInput)
	if err != nil {
		t.Fatal(err)
	}
	if connection.HasToken {
		t.Fatal("provider switch retained old provider's key")
	}
	// Replace then explicitly remove the key on the same provider.
	settingsInput.Token, settingsInput.Password = &key, password
	if _, err := service.Update(ctx, user.ID, connection.ID, settingsInput); err != nil {
		t.Fatal(err)
	}
	empty := ""
	settingsInput.Token, settingsInput.Password = &empty, ""
	connection, err = service.Update(ctx, user.ID, connection.ID, settingsInput)
	if err != nil || connection.HasToken {
		t.Fatal("key removal failed")
	}
	settingsInput.ProviderID = 9223372036854775807
	if _, err := service.Create(ctx, user.ID, settingsInput); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("expected unknown provider, got %v", err)
	}
	if _, err := service.Update(ctx, user.ID, connection.ID, settingsInput); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("expected unknown provider on update, got %v", err)
	}
	if err := service.Delete(ctx, user.ID+1, connection.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("another owner could delete connection")
	}
	connections, err := service.List(ctx, user.ID)
	if err != nil || len(connections) != 1 {
		t.Fatal("connection list incorrect")
	}
	if err := service.Delete(ctx, user.ID, connection.ID); err != nil {
		t.Fatal(err)
	}
	connections, err = service.List(ctx, user.ID)
	if err != nil || connections == nil || len(connections) != 0 {
		t.Fatal("expected empty connection list after delete")
	}
}
