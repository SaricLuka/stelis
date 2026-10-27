package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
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
	TokenHash [32]byte  `db:"token_hash"`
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
		return User{}, fmt.Errorf("get user by username: %w", err)
	}
	return user, nil
}

func (r *Repository) CreateSession(ctx context.Context, session Session) error {
	const query = `
		INSERT INTO public.sessions (user_id,
		                             token_hash,
		                             expires_at)
		VALUES (@user_id,
		        @token_hash,
		        @expires_at)
		RETURNING id
	`
	err := r.db.QueryRow(ctx, query, pgx.StructArgs(session)).Scan(&session.ID)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	return nil
}
