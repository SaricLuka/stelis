package apiconnection

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/server/internal/auth"
)

type sessionRepository struct {
	testRepository
	connections []models.Connection
	values      map[int64]RuntimeConnection
	failID      int64
}

func (r *sessionRepository) List(_ context.Context, userID int64) ([]models.Connection, error) {
	r.userID = userID
	return r.connections, r.err
}
func (r *sessionRepository) Credential(_ context.Context, userID, id int64) (RuntimeConnection, error) {
	r.userID = userID
	if r.err != nil {
		return RuntimeConnection{}, r.err
	}
	if id == r.failID {
		return RuntimeConnection{}, errors.New("credential lookup unavailable")
	}
	return r.values[id], nil
}
func TestSessionCredentialLifecycle(t *testing.T) {
	ctx := context.Background()
	ciphertext, err := encryptToken("saved-key", "Secret1!")
	if err != nil {
		t.Fatal(err)
	}
	repo := &sessionRepository{
		connections: []models.Connection{{ID: 1, HasToken: true}, {ID: 2, HasToken: true}, {ID: 3}, {ID: 4, HasToken: true}},
		values:      map[int64]RuntimeConnection{1: {Ciphertext: ciphertext}, 2: {Ciphertext: ciphertext}, 4: {Ciphertext: "unreadable-old-key"}},
	}
	s := &Service{repository: repo}
	defer s.Close()
	p := models.Principal{UserID: 42, SessionID: 7, ExpiresAt: time.Now().Add(24 * time.Hour)}
	if _, err := s.Resolve(ctx, p, 1); !errors.Is(err, ErrLoginRequired) {
		t.Fatal("key was available before login")
	}
	if err := s.UnlockSession(ctx, p, "Secret1!"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{1, 2} {
		result, err := s.Resolve(ctx, p, id)
		if err != nil || result.Token != "saved-key" {
			t.Fatal("login did not load all saved keys", err)
		}
	}
	if repo.userID != 42 {
		t.Fatal("wrong account loaded")
	}
	s.credentials.mu.Lock()
	session := s.credentials.sessions[p.SessionID]
	s.credentials.mu.Unlock()
	if session.expires != p.ExpiresAt || len(session.keys) != 2 {
		t.Fatal("keys must share login lifetime and skip unreadable credentials")
	}
	if _, err := s.Resolve(ctx, p, 4); !errors.Is(err, ErrCredential) {
		t.Fatal("unreadable key was accepted")
	}
	other := p
	other.SessionID++
	if _, err := s.Resolve(ctx, other, 1); !errors.Is(err, ErrLoginRequired) {
		t.Fatal("keys crossed sessions")
	}
	other = p
	other.UserID++
	if _, err := s.Resolve(ctx, other, 1); !errors.Is(err, ErrLoginRequired) {
		t.Fatal("keys crossed users")
	}
	repo.values[1] = RuntimeConnection{Ciphertext: "replacement-key"}
	if _, err := s.Resolve(ctx, p, 1); !errors.Is(err, ErrCredential) {
		t.Fatal("old key survived connection edit")
	}
	repo.values[1] = RuntimeConnection{Ciphertext: ciphertext}
	repo.err = ErrNotFound
	if _, err := s.Resolve(ctx, p, 1); !errors.Is(err, ErrNotFound) {
		t.Fatal("cached key bypassed ownership check")
	}
	repo.err = nil
	s.LockSession(p.SessionID)
	if _, err := s.Resolve(ctx, p, 1); !errors.Is(err, ErrLoginRequired) {
		t.Fatal("logout retained cached keys")
	}
	for _, key := range session.keys {
		for _, b := range key.token {
			if b != 0 {
				t.Fatal("cached key not cleared")
			}
		}
	}
	if err := s.UnlockSession(ctx, p, "Secret1!"); err != nil {
		t.Fatal(err)
	}
	s.credentials.mu.Lock()
	s.credentials.sessions[p.SessionID].expires = time.Now().Add(-time.Second)
	s.credentials.mu.Unlock()
	if _, err := s.Resolve(ctx, p, 1); !errors.Is(err, ErrLoginRequired) {
		t.Fatal("expired login retained keys")
	}
	repo.failID = 2
	if err := s.UnlockSession(ctx, p, "Secret1!"); err == nil {
		t.Fatal("credential lookup error ignored")
	}
	if _, err := s.Resolve(ctx, p, 1); !errors.Is(err, ErrLoginRequired) {
		t.Fatal("failed login retained partial keys")
	}
	p.ExpiresAt = time.Now().Add(-time.Second)
	if err := s.UnlockSession(ctx, p, "Secret1!"); !errors.Is(err, ErrLoginRequired) {
		t.Fatal("expired session accepted")
	}
}

func TestDecryptRejectsUnsupportedProfile(t *testing.T) {
	if _, err := decryptToken("invalid", "password"); !errors.Is(err, ErrCredential) {
		t.Fatal("invalid ciphertext accepted")
	}
	ciphertext, err := encryptToken("key", "Secret1!")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decryptToken(ciphertext, "Wrong1!"); !errors.Is(err, ErrCredential) {
		t.Fatal("wrong password accepted")
	}
	plaintext, err := decryptToken(ciphertext, "Secret1!")
	if err != nil || plaintext != "key" {
		t.Fatal("decrypt failed")
	}
}

func TestSavedKeysAreLoadedOnlyForSavingSession(t *testing.T) {
	ctx := context.Background()
	repo := &sessionRepository{values: make(map[int64]RuntimeConnection)}
	s := &Service{repository: repo, passwords: passwordVerifierFunc(func(_ context.Context, userID int64, password string) error {
		if userID != 42 || password != "Secret1!" {
			return auth.ErrInvalidCredentials
		}
		return nil
	})}
	defer s.Close()
	p := models.Principal{UserID: 42, SessionID: 7, ExpiresAt: time.Now().Add(24 * time.Hour)}
	other := p
	other.SessionID++
	if err := s.UnlockSession(ctx, p, "Secret1!"); err != nil {
		t.Fatal(err)
	}
	if err := s.UnlockSession(ctx, other, "Secret1!"); err != nil {
		t.Fatal(err)
	}
	key := "new-key"
	settings := contracts.ConnectionSettings{Name: "New connection", ProviderID: 3, Token: &key, Password: "Secret1!"}
	connection, err := s.Create(ctx, p, settings)
	if err != nil {
		t.Fatal(err)
	}
	repo.values[connection.ID] = RuntimeConnection{Ciphertext: *repo.connection.TokenEncrypted}
	if value, err := s.Resolve(ctx, p, connection.ID); err != nil || value.Token != key {
		t.Fatal("new key unavailable without re-login", err)
	}
	if _, err := s.Resolve(ctx, other, connection.ID); !errors.Is(err, ErrCredential) {
		t.Fatal("new key leaked into another session")
	}
	s.credentials.mu.Lock()
	session := s.credentials.sessions[p.SessionID]
	original := session.keys[connection.ID].token
	s.credentials.mu.Unlock()
	settings.Token, settings.Password = nil, ""
	if _, err := s.Update(ctx, p, connection.ID, settings); err != nil {
		t.Fatal(err)
	}
	if value, err := s.Resolve(ctx, p, connection.ID); err != nil || value.Token != key {
		t.Fatal("metadata update discarded key", err)
	}
	replacement := "replacement-key"
	settings.Token, settings.Password = &replacement, "Secret1!"
	if _, err := s.Update(ctx, p, connection.ID, settings); err != nil {
		t.Fatal(err)
	}
	repo.values[connection.ID] = RuntimeConnection{Ciphertext: *repo.connection.TokenEncrypted}
	if value, err := s.Resolve(ctx, p, connection.ID); err != nil || value.Token != replacement {
		t.Fatal("replacement key unavailable without re-login", err)
	}
	for _, b := range original {
		if b != 0 {
			t.Fatal("replaced cached key was not cleared")
		}
	}
	if session.expires != p.ExpiresAt {
		t.Fatal("saving a key extended the login session")
	}
	settings.Password = "Wrong1!"
	if _, err := s.Update(ctx, p, connection.ID, settings); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatal("wrong password accepted")
	}
	if value, err := s.Resolve(ctx, p, connection.ID); err != nil || value.Token != replacement {
		t.Fatal("failed verification changed cached key")
	}
	settings.Password = "Secret1!"
	repo.err = errors.New("database unavailable")
	if _, err := s.Update(ctx, p, connection.ID, settings); err == nil {
		t.Fatal("database failure ignored")
	}
	repo.err = nil
	if value, err := s.Resolve(ctx, p, connection.ID); err != nil || value.Token != replacement {
		t.Fatal("failed save changed cached key")
	}
	empty := ""
	settings.Token, settings.Password = &empty, ""
	if _, err := s.Update(ctx, p, connection.ID, settings); err != nil {
		t.Fatal(err)
	}
	if _, ok := session.keys[connection.ID]; ok {
		t.Fatal("removed key remained cached")
	}
}

func TestSavingKeyCreatesSessionCacheWhenMissing(t *testing.T) {
	repo := &sessionRepository{values: make(map[int64]RuntimeConnection)}
	s := &Service{repository: repo, passwords: passwordVerifierFunc(func(context.Context, int64, string) error { return nil })}
	defer s.Close()
	p := models.Principal{UserID: 42, SessionID: 7, ExpiresAt: time.Now().Add(time.Hour)}
	key := "saved-after-restart"
	connection, err := s.Create(context.Background(), p, contracts.ConnectionSettings{Name: "New", ProviderID: 3, Token: &key, Password: "Secret1!"})
	if err != nil {
		t.Fatal(err)
	}
	repo.values[connection.ID] = RuntimeConnection{Ciphertext: *repo.connection.TokenEncrypted}
	if value, err := s.Resolve(context.Background(), p, connection.ID); err != nil || value.Token != key {
		t.Fatal("saving did not initialize current session cache", err)
	}
}
