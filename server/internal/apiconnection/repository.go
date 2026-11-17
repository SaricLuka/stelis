package apiconnection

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

// Settings management does not need to load stored credentials.
const connectionColumns = `id, user_id, api_provider_id, name, token_encrypted IS NOT NULL, created_at, updated_at`

func scanConnection(row pgx.Row) (models.Connection, error) {
	var connection models.Connection
	err := row.Scan(
		&connection.ID,
		&connection.UserID,
		&connection.ProviderID,
		&connection.Name,
		&connection.HasToken,
		&connection.CreatedAt,
		&connection.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Connection{}, ErrNotFound
	}
	var databaseError *pgconn.PgError
	if errors.As(err, &databaseError) && databaseError.Code == "23503" && databaseError.ConstraintName == "api_api_provider_id_fkey" {
		return models.Connection{}, ErrProviderNotFound
	}
	if err != nil {
		return models.Connection{}, serror.New("read API connection", err)
	}
	return connection, nil
}

func (r *Repository) List(ctx context.Context, userID int64) ([]models.Connection, error) {
	const query = `
		SELECT ` + connectionColumns + `
		FROM public.api
		WHERE user_id = @user_id
		ORDER BY id
	`
	rows, err := r.db.Query(ctx, query, pgx.StrictNamedArgs{"user_id": userID})
	if err != nil {
		return nil, serror.New("list API connections", err)
	}
	defer rows.Close()
	connections := make([]models.Connection, 0)
	for rows.Next() {
		connection, err := scanConnection(rows)
		if err != nil {
			return nil, err
		}
		connections = append(connections, connection)
	}
	if err := rows.Err(); err != nil {
		return nil, serror.New("list API connections", err)
	}
	return connections, nil
}

func (r *Repository) Get(ctx context.Context, userID, id int64) (models.Connection, error) {
	const query = `
		SELECT ` + connectionColumns + `
		FROM public.api
		WHERE user_id = @user_id
		  AND id = @id
	`
	return scanConnection(r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{
		"user_id": userID,
		"id":      id,
	}))
}

func (r *Repository) Create(ctx context.Context, connection models.Connection) (models.Connection, error) {
	const query = `
		INSERT INTO public.api (user_id, api_provider_id, name, token_encrypted)
		VALUES (@user_id, @provider_id, @name, @token_encrypted)
		RETURNING ` + connectionColumns
	return scanConnection(r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{
		"user_id":         connection.UserID,
		"provider_id":     connection.ProviderID,
		"name":            connection.Name,
		"token_encrypted": connection.TokenEncrypted,
	}))
}

func (r *Repository) Update(ctx context.Context, connection models.Connection, replaceToken bool) (models.Connection, error) {
	const query = `
		UPDATE public.api
		SET name = @name,
		    token_encrypted = CASE
		        WHEN @replace_token THEN @token_encrypted
		        WHEN api_provider_id <> @provider_id THEN NULL
		        ELSE token_encrypted
		    END,
		    api_provider_id = @provider_id
		WHERE user_id = @user_id
		  AND id = @id
		RETURNING ` + connectionColumns
	return scanConnection(r.db.QueryRow(ctx, query, pgx.StrictNamedArgs{
		"user_id":         connection.UserID,
		"id":              connection.ID,
		"provider_id":     connection.ProviderID,
		"name":            connection.Name,
		"token_encrypted": connection.TokenEncrypted,
		"replace_token":   replaceToken,
	}))
}

func (r *Repository) Delete(ctx context.Context, userID, id int64) error {
	const query = `
		DELETE FROM public.api
		WHERE user_id = @user_id
		  AND id = @id
	`
	result, err := r.db.Exec(ctx, query, pgx.StrictNamedArgs{
		"user_id": userID,
		"id":      id,
	})
	if err != nil {
		return serror.New("delete API connection", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repository) ListProviders(ctx context.Context) ([]models.Provider, error) {
	const query = `
		SELECT id,
		       name,
		       base_url,
		       api_protocol_id,
		       created_at,
		       updated_at
		FROM public.api_provider
		ORDER BY id
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, serror.New("list API providers", err)
	}
	defer rows.Close()
	providers := make([]models.Provider, 0)
	for rows.Next() {
		var provider models.Provider
		if err := rows.Scan(&provider.ID, &provider.Name, &provider.BaseURL, &provider.ProtocolID, &provider.CreatedAt, &provider.UpdatedAt); err != nil {
			return nil, serror.New("read API provider", err)
		}
		providers = append(providers, provider)
	}
	if err := rows.Err(); err != nil {
		return nil, serror.New("list API providers", err)
	}
	return providers, nil
}

func (r *Repository) Credential(ctx context.Context, userID, id int64) (RuntimeConnection, error) {
	const query = `
		SELECT protocol.name,
		       p.base_url,
		       COALESCE(a.token_encrypted, '')
		FROM public.api a
		JOIN public.api_provider p ON p.id = a.api_provider_id
		JOIN public.api_protocol protocol ON protocol.id = p.api_protocol_id
		WHERE a.user_id = $1
		  AND a.id = $2
	`
	var result RuntimeConnection
	err := r.db.QueryRow(ctx, query, userID, id).Scan(&result.Protocol, &result.BaseURL, &result.Ciphertext)
	if errors.Is(err, pgx.ErrNoRows) {
		return RuntimeConnection{}, ErrNotFound
	}
	if err != nil {
		return RuntimeConnection{}, serror.New("read runtime connection", err)
	}
	return result, nil
}

func (r *Repository) ListProtocols(ctx context.Context) ([]models.Protocol, error) {
	const query = `
		SELECT id,
		       name,
		       created_at,
		       updated_at
		FROM public.api_protocol
		ORDER BY id
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, serror.New("list API protocols", err)
	}
	defer rows.Close()
	protocols, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Protocol])
	if err != nil {
		return nil, serror.New("read API protocol", err)
	}
	if protocols == nil {
		protocols = []models.Protocol{}
	}
	return protocols, nil
}
