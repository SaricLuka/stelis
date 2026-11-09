package auth

import (
	"context"
	"errors"
	"time"

	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           int64  `db:"id"`
	Username     string `db:"username"`
	PasswordHash string `db:"password_hash"`
	RoleID       int64  `db:"role_id"`
}

type Session struct {
	ID        int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	TokenHash []byte    `db:"token_hash"`
	ExpiresAt time.Time `db:"expires_at"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (User, error) {
	const query = `
        SELECT id,
               username,
               password_hash,
               role_id
        FROM public.users
        WHERE username = @username
	`

	var user User
	err := r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{"username": username}).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.RoleID,
	)
	if err != nil {
		return User{}, serror.New("get user by username", err)
	}
	return user, nil
}

func (r *Repository) CreateUser(ctx context.Context, username, passwordHash string) error {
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
		"role_name":     "user",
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

func (r *Repository) CreateSession(ctx context.Context, session Session) error {
	const query = `
		INSERT INTO public.sessions (user_id,
		                             token_hash,
		                             expires_at)
		VALUES (@user_id,
		        @token_hash,
		        @expires_at)
	`
	_, err := r.db.Exec(ctx, query, pgx.StructArgs(session))
	if err != nil {
		return serror.New("create session", err)
	}

	return nil
}

func (r *Repository) GetSessionPrincipal(ctx context.Context, tokenHash []byte) (Principal, error) {
	const query = `
		SELECT s.id, s.user_id, r.name, s.expires_at
		FROM public.sessions s
		JOIN public.users u ON u.id = s.user_id
		JOIN public.role r ON r.id = u.role_id
		WHERE s.token_hash = @token_hash
	`
	var principal Principal
	err := r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{"token_hash": tokenHash}).Scan(
		&principal.SessionID, &principal.UserID, &principal.Role, &principal.ExpiresAt,
	)
	if err != nil {
		return Principal{}, serror.New("get session principal", err)
	}
	return principal, nil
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
