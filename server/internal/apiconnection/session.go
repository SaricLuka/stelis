package apiconnection

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/SaricLuka/stelis/internal/models"
)

var (
	ErrLoginRequired = errors.New("login required to load saved API keys")
	ErrCredential    = errors.New("saved API key unavailable")
)

// RuntimeConnection is internal to backend execution and must never be serialized.
type RuntimeConnection struct {
	Protocol   string `json:"-"`
	BaseURL    string `json:"-"`
	Token      string `json:"-"`
	Ciphertext string `json:"-"`
}

type sessionKey struct {
	token      []byte
	ciphertext string
}
type sessionCredentials struct {
	userID  int64
	expires time.Time
	keys    map[int64]sessionKey
	timer   *time.Timer
}
type credentialCache struct {
	mu       sync.Mutex
	sessions map[int64]*sessionCredentials
}

func (c *credentialCache) removeLocked(sessionID int64) {
	if session := c.sessions[sessionID]; session != nil {
		session.timer.Stop()
		for _, key := range session.keys {
			clear(key.token)
		}
		delete(c.sessions, sessionID)
	}
}

// UnlockSession loads keys once, using the password already verified by login.
// No account password is retained and no separate unlock lifetime is used.
func (s *Service) UnlockSession(ctx context.Context, principal models.Principal, password string) error {
	if !principal.ExpiresAt.After(time.Now()) {
		return ErrLoginRequired
	}
	connections, err := s.repository.List(ctx, principal.UserID)
	if err != nil {
		return err
	}
	keys := make(map[int64]sessionKey)
	committed := false
	defer func() {
		if !committed {
			for _, key := range keys {
				clear(key.token)
			}
		}
	}()
	for _, connection := range connections {
		if !connection.HasToken {
			continue
		}
		credential, err := s.repository.Credential(ctx, principal.UserID, connection.ID)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if credential.Ciphertext == "" {
			continue
		}
		token, err := decryptToken(credential.Ciphertext, password)
		// Decryption failures mean this saved key is unreadable, not a failed login.
		if err != nil {
			continue
		}
		keys[connection.ID] = sessionKey{token: []byte(token), ciphertext: credential.Ciphertext}
	}
	session := &sessionCredentials{userID: principal.UserID, expires: principal.ExpiresAt, keys: keys}
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	s.credentials.storeLocked(principal.SessionID, session)
	committed = true
	return nil
}

// LockSession clears the session's keys on logout or login failure.
func (s *Service) LockSession(sessionID int64) {
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	s.credentials.removeLocked(sessionID)
}

// Resolve reloads ownership and ciphertext so stale keys cannot survive connection edits.
func (s *Service) Resolve(ctx context.Context, principal models.Principal, id int64) (RuntimeConnection, error) {
	credential, err := s.repository.Credential(ctx, principal.UserID, id)
	if err != nil {
		return RuntimeConnection{}, err
	}
	if credential.Ciphertext == "" {
		return credential, nil
	}
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	session := s.credentials.sessions[principal.SessionID]
	if session == nil || session.userID != principal.UserID {
		return RuntimeConnection{}, ErrLoginRequired
	}
	if !session.expires.After(time.Now()) {
		s.credentials.removeLocked(principal.SessionID)
		return RuntimeConnection{}, ErrLoginRequired
	}
	key, ok := session.keys[id]
	if !ok || key.ciphertext != credential.Ciphertext {
		return RuntimeConnection{}, ErrCredential
	}
	credential.Token = string(key.token)
	return credential, nil
}

// Close clears all session keys on server shutdown.
func (s *Service) Close() {
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	for id := range s.credentials.sessions {
		s.credentials.removeLocked(id)
	}
}

// storeLocked installs a session and its login expiry; the caller holds mu.
func (c *credentialCache) storeLocked(sessionID int64, session *sessionCredentials) {
	if c.sessions == nil {
		c.sessions = make(map[int64]*sessionCredentials)
	}
	c.removeLocked(sessionID)
	c.sessions[sessionID] = session
	session.timer = time.AfterFunc(time.Until(session.expires), func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.sessions[sessionID] == session {
			c.removeLocked(sessionID)
		}
	})
}

// setSessionKey loads a newly saved key only into the session that saved it.
// The password was already verified before encryption and is not retained.
func (s *Service) setSessionKey(principal models.Principal, id int64, token string, ciphertext *string) {
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	session := s.credentials.sessions[principal.SessionID]
	if session != nil && session.userID != principal.UserID {
		return
	}
	if !principal.ExpiresAt.After(time.Now()) {
		return
	}
	if session != nil && !session.expires.After(time.Now()) {
		s.credentials.removeLocked(principal.SessionID)
		session = nil
	}
	if session == nil {
		if ciphertext == nil {
			return
		}
		session = &sessionCredentials{userID: principal.UserID, expires: principal.ExpiresAt, keys: make(map[int64]sessionKey)}
		s.credentials.storeLocked(principal.SessionID, session)
	}
	clear(session.keys[id].token)
	if ciphertext == nil {
		delete(session.keys, id)
		return
	}
	session.keys[id] = sessionKey{token: []byte(token), ciphertext: *ciphertext}
}
