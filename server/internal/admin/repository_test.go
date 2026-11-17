package admin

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
	"github.com/SaricLuka/stelis/server/internal/apiconnection"
	"github.com/SaricLuka/stelis/server/internal/auth"
	"github.com/SaricLuka/stelis/server/internal/config"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Opt in against an initialized development database; temporary rows are cleaned up.
func TestPostgresAdminLifecycle(t *testing.T) {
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

	repo := NewRepository(db)
	roles, err := repo.ListRoles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var adminID, userID int64
	for _, role := range roles {
		if role.CreatedAt.IsZero() || role.UpdatedAt.IsZero() {
			t.Fatal("missing role timestamps")
		}
		if role.Name == "admin" {
			adminID = role.ID
		}
		if role.Name == "user" {
			userID = role.ID
		}
	}
	if adminID == 0 || userID == 0 {
		t.Fatal("initialize admin and user roles")
	}
	suffix := uuid.NewString()[:20]
	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, time.Hour)
	credentials := contracts.Credentials{Username: "admin_test_" + suffix, Password: "Database1!"}
	if err := authService.Register(ctx, credentials); err != nil {
		t.Fatal(err)
	}
	user, err := authRepo.GetUserByUsername(ctx, credentials.Username)
	if err != nil {
		t.Fatal(err)
	}
	var providerID int64
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.Exec(cleanupCtx, `DELETE FROM public.users WHERE id=$1`, user.ID); err != nil {
			t.Error("clean up user failed")
		}
		if providerID != 0 {
			if _, err := db.Exec(cleanupCtx, `DELETE FROM public.api_provider WHERE id=$1`, providerID); err != nil {
				t.Error("clean up provider failed")
			}
		}
	}()

	// An existing ordinary user must keep both its role and original password.
	if err := authService.EnsureAdmin(ctx, credentials.Username, user.PasswordHash); err != nil {
		t.Fatal(err)
	}
	preserved, err := authRepo.GetUserByUsername(ctx, credentials.Username)
	if err != nil || preserved.RoleID != user.RoleID || preserved.PasswordHash != user.PasswordHash {
		t.Fatal("bootstrap changed an existing user")
	}
	adminCredentials := contracts.Credentials{Username: "bootstrap_" + suffix, Password: "Bootstrap1!"}
	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.Exec(cleanupCtx, `DELETE FROM public.users WHERE username=$1`, adminCredentials.Username); err != nil {
			t.Error("clean up initial admin failed")
		}
	}()
	adminHash, err := bcrypt.GenerateFromPassword([]byte(adminCredentials.Password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := authService.EnsureAdmin(ctx, adminCredentials.Username, string(adminHash)); err != nil {
		t.Fatal(err)
	}
	initialAdmin, err := authRepo.GetUserByUsername(ctx, adminCredentials.Username)
	if err != nil || initialAdmin.RoleID != adminID || initialAdmin.PasswordHash != string(adminHash) {
		t.Fatal("initial account is not an admin")
	}
	if _, err := authService.Login(ctx, adminCredentials); err != nil {
		t.Fatal("initial admin cannot log in")
	}
	// Repeated and concurrent inserts must never replace existing account data.
	if err := authRepo.CreateUser(ctx, adminCredentials.Username, user.PasswordHash, "admin"); !errors.Is(err, auth.ErrUsernameTaken) {
		t.Fatal(err)
	}
	if err := authService.EnsureAdmin(ctx, adminCredentials.Username, user.PasswordHash); err != nil {
		t.Fatal(err)
	}
	if _, err := authService.Login(ctx, adminCredentials); err != nil {
		t.Fatal("initial admin password changed")
	}
	token, err := authService.Login(ctx, credentials)
	if err != nil {
		t.Fatal(err)
	}
	principal, err := authService.Authenticate(ctx, token.SessionToken)
	if err != nil {
		t.Fatal(err)
	}

	users, err := repo.ListUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	foundUser := false
	for _, listed := range users {
		if listed.PasswordHash != "" {
			t.Fatal("list loaded a password hash")
		}
		if listed.ID == user.ID {
			foundUser = true
			if listed.Username != user.Username || listed.RoleID != userID || listed.CreatedAt.IsZero() || listed.UpdatedAt.IsZero() {
				t.Fatal("incorrect user metadata")
			}
		}
	}
	if !foundUser {
		t.Fatal("created user absent from list")
	}
	sessions, err := repo.ListSessions(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 {
		t.Fatal("listing included another user's sessions")
	}
	adminSessions, err := repo.ListSessions(ctx, initialAdmin.ID)
	if err != nil || len(adminSessions) != 2 {
		t.Fatal("incorrect admin session list")
	}
	for _, session := range adminSessions {
		if session.UserID != initialAdmin.ID {
			t.Fatal("another user's session exposed")
		}
	}
	missingSessions, err := repo.ListSessions(ctx, 9223372036854775807)
	if err != nil || missingSessions == nil || len(missingSessions) != 0 {
		t.Fatal("expected empty array for user without sessions")
	}
	foundSession := false
	for _, listed := range sessions {
		if len(listed.TokenHash) != 0 {
			t.Fatal("list loaded a token hash")
		}
		if listed.ID == principal.SessionID {
			foundSession = true
			if listed.UserID != user.ID || listed.ExpiresAt.IsZero() || listed.CreatedAt.IsZero() || listed.UpdatedAt.IsZero() {
				t.Fatal("incorrect session metadata")
			}
		}
	}
	if !foundSession {
		t.Fatal("created session absent from list")
	}
	if err := repo.ChangeRole(ctx, user.ID, adminID); err != nil {
		t.Fatal(err)
	}
	updated, err := authService.Authenticate(ctx, token.SessionToken)
	if err != nil || updated.Role != "admin" {
		t.Fatal("role change not applied to existing session")
	}
	if err := repo.ChangeRole(ctx, user.ID, 9223372036854775807); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("expected unknown role, got %v", err)
	}
	if err := repo.DeleteSession(ctx, principal.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, err := authService.Authenticate(ctx, token.SessionToken); !errors.Is(err, auth.ErrInvalidSession) {
		t.Fatal("revoked session still valid")
	}
	if err := repo.DeleteSession(ctx, principal.SessionID); !errors.Is(err, ErrNotFound) {
		t.Fatal("missing session not reported")
	}
	connections := apiconnection.NewRepository(db)
	protocols, err := connections.ListProtocols(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var protocolID int64
	for _, protocol := range protocols {
		if protocol.CreatedAt.IsZero() || protocol.UpdatedAt.IsZero() {
			t.Fatal("missing protocol timestamps")
		}
		if protocol.Name == "anthropic" {
			protocolID = protocol.ID
		}
	}
	if protocolID == 0 {
		t.Fatal("initialize Anthropic protocol preset")
	}
	providerSettings := contracts.ProviderSettings{ProtocolID: protocolID, Name: "Admin test " + suffix, BaseURL: "https://example.com/v1"}
	unknown := providerSettings
	unknown.ProtocolID = 9223372036854775807
	if _, err := repo.CreateProvider(ctx, unknown); !errors.Is(err, ErrProtocolNotFound) {
		t.Fatal("unknown protocol ID accepted", err)
	}
	provider, err := repo.CreateProvider(ctx, providerSettings)
	if err != nil {
		t.Fatal(err)
	}
	providerID = provider.ID
	if provider.ProtocolID != providerSettings.ProtocolID {
		t.Fatal("protocol ID not persisted")
	}
	if provider.CreatedAt.IsZero() || provider.UpdatedAt.IsZero() {
		t.Fatal("missing provider timestamps")
	}
	if _, err := repo.CreateProvider(ctx, providerSettings); !errors.Is(err, ErrProviderExists) {
		t.Fatalf("expected duplicate provider, got %v", err)
	}
	var connectionID int64
	if err := db.QueryRow(ctx, `INSERT INTO public.api (user_id,api_provider_id,name) VALUES ($1,$2,'Admin test') RETURNING id`, user.ID, provider.ID).Scan(&connectionID); err != nil {
		t.Fatal(err)
	}
	catalog, err := connections.ListProviders(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range catalog {
		if item.ID == provider.ID {
			found = true
			if item.ProtocolID != providerSettings.ProtocolID {
				t.Fatal("catalog omitted protocol ID")
			}
		}
	}
	if !found {
		t.Fatal("new provider missing from catalog")
	}
	runtime, err := connections.Credential(ctx, user.ID, connectionID)
	if err != nil || runtime.Protocol != "anthropic" {
		t.Fatal("runtime protocol name not resolved from FK", err)
	}
	token, err = authService.Login(ctx, credentials)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteUser(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := authService.Authenticate(ctx, token.SessionToken); !errors.Is(err, auth.ErrInvalidSession) {
		t.Fatal("deleted user session still valid")
	}
	for _, table := range []string{"api", "sessions"} {
		var count int
		if err := db.QueryRow(ctx, `SELECT count(*) FROM public.`+table+` WHERE user_id=$1`, user.ID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("user deletion did not cascade to %s", table)
		}
	}
	if err := repo.DeleteUser(ctx, user.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("missing user not reported")
	}
	if err := repo.ChangeRole(ctx, user.ID, adminID); !errors.Is(err, ErrNotFound) {
		t.Fatal("missing role target not reported")
	}
}
