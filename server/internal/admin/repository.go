// Package admin manages administrator operations on accounts and catalogs.
package admin

import (
	"context"
	"errors"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("user or session not found")
	ErrRoleNotFound     = errors.New("role not found")
	ErrProviderExists   = errors.New("provider name already exists")
	ErrProtocolNotFound = errors.New("protocol not found")
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func mutationResult(result pgconn.CommandTag, err error, operation string) error {
	if err != nil {
		return serror.New(operation, err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) DeleteUser(ctx context.Context, id int64) error {
	const query = `
		DELETE FROM public.users
		WHERE id = $1
	`
	result, err := r.db.Exec(ctx, query, id)
	return mutationResult(result, err, "delete user")
}

func (r *Repository) DeleteSession(ctx context.Context, id int64) error {
	const query = `
		DELETE FROM public.sessions
		WHERE id = $1
	`
	result, err := r.db.Exec(ctx, query, id)
	return mutationResult(result, err, "revoke session")
}

func (r *Repository) ChangeRole(ctx context.Context, userID, roleID int64) error {
	const query = `
		UPDATE public.users
		SET role_id = $2
		WHERE id = $1
	`
	result, err := r.db.Exec(ctx, query, userID, roleID)
	var databaseError *pgconn.PgError
	if errors.As(err, &databaseError) && databaseError.Code == "23503" && databaseError.ConstraintName == "users_role_id_fkey" {
		return ErrRoleNotFound
	}
	return mutationResult(result, err, "change user role")
}

func (r *Repository) ListRoles(ctx context.Context) (contracts.Roles, error) {
	const query = `
		SELECT id,
		       name,
		       description,
		       created_at,
		       updated_at
		FROM public.role
		ORDER BY id
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, serror.New("list roles", err)
	}
	defer rows.Close()
	roles, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Role])
	if err != nil {
		return nil, serror.New("read roles", err)
	}
	if roles == nil {
		roles = []models.Role{}
	}
	return roles, nil
}

func (r *Repository) CreateProvider(ctx context.Context, settings contracts.ProviderSettings) (models.Provider, error) {
	const query = `
		INSERT INTO public.api_provider (name, base_url, api_protocol_id)
		VALUES ($1, $2, $3)
		RETURNING id,
		          name,
		          base_url,
		          api_protocol_id,
		          created_at,
		          updated_at
	`
	var provider models.Provider
	err := r.db.QueryRow(ctx, query, settings.Name, settings.BaseURL, settings.ProtocolID).Scan(&provider.ID, &provider.Name, &provider.BaseURL, &provider.ProtocolID, &provider.CreatedAt, &provider.UpdatedAt)
	var databaseError *pgconn.PgError
	if errors.As(err, &databaseError) && databaseError.Code == "23503" && databaseError.ConstraintName == "api_provider_api_protocol_id_fkey" {
		return models.Provider{}, ErrProtocolNotFound
	}
	if errors.As(err, &databaseError) && databaseError.Code == "23505" && databaseError.ConstraintName == "api_provider_name_key" {
		return models.Provider{}, ErrProviderExists
	}
	if err != nil {
		return models.Provider{}, serror.New("create API provider", err)
	}
	return provider, nil
}

// ListUsers never loads password hashes into account listings.
func (r *Repository) ListUsers(ctx context.Context) (contracts.Users, error) {
	const query = `
		SELECT id,
		       username,
		       role_id,
		       created_at,
		       updated_at
		FROM public.users
		ORDER BY id
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, serror.New("list users", err)
	}
	defer rows.Close()
	users, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[models.User])
	if err != nil {
		return nil, serror.New("read users", err)
	}
	if users == nil {
		users = []models.User{}
	}
	return users, nil
}

// ListSessions lists only the given user's sessions, including expired sessions,
// without loading token hashes.
func (r *Repository) ListSessions(ctx context.Context, userID int64) (contracts.Sessions, error) {
	const query = `
		SELECT id,
		       user_id,
		       expires_at,
		       created_at,
		       updated_at
		FROM public.sessions
		WHERE user_id = $1
		ORDER BY id
	`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, serror.New("list sessions", err)
	}
	defer rows.Close()
	sessions, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[models.Session])
	if err != nil {
		return nil, serror.New("read sessions", err)
	}
	if sessions == nil {
		sessions = []models.Session{}
	}
	return sessions, nil
}
