package auth

import (
	"context"
	"errors"

	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	const query = `
        SELECT id,
               username,
               password_hash,
               role_id,
               created_at,
               updated_at
        FROM public.users
        WHERE username = @username
	`

	return scanUser(r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{"username": username}))
}

func (r *Repository) CreateUser(ctx context.Context, username, passwordHash, roleName string) error {
	const query = `
		INSERT INTO public.users (username,
		                          password_hash,
		                          role_id)
		VALUES (@username,
		        @password_hash,
		        (SELECT id FROM public.role WHERE name = @role_name))
	`
	_, err := r.db.Exec(ctx, query, pgx.StrictNamedArgs{
		"username":      username,
		"password_hash": passwordHash,
		"role_name":     roleName,
	})
	var databaseError *pgconn.PgError
	if errors.As(err, &databaseError) && databaseError.Code == "23505" && databaseError.ConstraintName == "users_username_key" {
		return ErrUsernameTaken
	}
	if err != nil {
		return serror.New("create user", err)
	}
	return nil
}

func (r *Repository) CreateSession(ctx context.Context, session models.Session) (models.Session, error) {
	const query = `
		INSERT INTO public.sessions (user_id, token_hash, expires_at)
		VALUES (@user_id, @token_hash, @expires_at)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{"user_id": session.UserID, "token_hash": session.TokenHash, "expires_at": session.ExpiresAt}).Scan(&session.ID, &session.CreatedAt, &session.UpdatedAt)
	if err != nil {
		return models.Session{}, serror.New("create session", err)
	}
	return session, nil
}

func (r *Repository) GetSessionPrincipal(ctx context.Context, tokenHash []byte) (models.Principal, error) {
	const query = `
		SELECT s.id, s.user_id, r.name, s.expires_at
		FROM public.sessions s
		JOIN public.users u ON u.id = s.user_id
		JOIN public.role r ON r.id = u.role_id
		WHERE s.token_hash = @token_hash
	`
	return scanPrincipal(r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{"token_hash": tokenHash}))
}

func (r *Repository) DeleteSession(ctx context.Context, sessionID int64) error {
	const query = `
		DELETE FROM public.sessions
		WHERE id = @session_id
	`
	_, err := r.db.Exec(ctx, query, pgx.StrictNamedArgs{"session_id": sessionID})
	if err != nil {
		return serror.New("delete session", err)
	}
	return nil
}

// GetPasswordHash retrieves only the verifier needed for a sensitive operation.
func (r *Repository) GetPasswordHash(ctx context.Context, userID int64) (string, error) {
	const query = `SELECT password_hash FROM public.users WHERE id = @user_id`
	return scanPasswordHash(r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{"user_id": userID}))
}

func scanUser(row pgx.Row) (models.User, error) {
	var user models.User
	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.RoleID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return models.User{}, serror.New("get user by username", err)
	}
	return user, nil
}

func scanPrincipal(row pgx.Row) (models.Principal, error) {
	var principal models.Principal
	err := row.Scan(
		&principal.SessionID, &principal.UserID, &principal.Role, &principal.ExpiresAt,
	)
	if err != nil {
		return models.Principal{}, serror.New("get session principal", err)
	}
	return principal, nil
}

func scanPasswordHash(row pgx.Row) (string, error) {
	var hash string
	if err := row.Scan(&hash); err != nil {
		return "", serror.New("get account password hash", err)
	}
	return hash, nil
}
