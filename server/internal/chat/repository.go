package chat

import (
	"context"
	"errors"

	"github.com/SaricLuka/stelis/internal/contracts"
	"github.com/SaricLuka/stelis/internal/models"
	"github.com/SaricLuka/stelis/internal/serror"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const chatColumns = `id, user_id, connection_id, model, title, revision, created_at, updated_at`

func scanChat(row pgx.Row) (models.Chat, error) {
	var chat models.Chat
	err := row.Scan(&chat.ID, &chat.UserID, &chat.ConnectionID, &chat.Model, &chat.Title, &chat.Revision, &chat.CreatedAt, &chat.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Chat{}, ErrNotFound
	}
	if err != nil {
		return models.Chat{}, serror.New("read chat", err)
	}
	return chat, nil
}

func (r *Repository) Create(ctx context.Context, userID int64, settings contracts.ChatSettings) (models.Chat, error) {
	const query = `
		INSERT INTO public.chat (user_id, connection_id, model, title)
		SELECT $1, id, $3, $4
		FROM public.api
		WHERE user_id = $1
		  AND id = $2
		RETURNING ` + chatColumns
	return scanChat(r.db.QueryRow(ctx, query,
		userID, settings.ConnectionID, settings.Model, settings.Title))
}

func (r *Repository) Get(ctx context.Context, userID, id int64) (models.Chat, error) {
	const query = `
		SELECT ` + chatColumns + `
		FROM public.chat
		WHERE user_id = $1
		  AND id = $2
	`
	return scanChat(r.db.QueryRow(ctx, query, userID, id))
}

func (r *Repository) List(ctx context.Context, userID int64, before int64, limit int) (contracts.Chats, error) {
	const query = `
		SELECT ` + chatColumns + `
		FROM public.chat
		WHERE user_id = $1
		  AND ($2::bigint = 0 OR id < $2)
		ORDER BY id DESC
		LIMIT $3
	`
	rows, err := r.db.Query(ctx, query, userID, before, limit)
	if err != nil {
		return nil, serror.New("list chats", err)
	}
	defer rows.Close()
	result := contracts.Chats{}
	for rows.Next() {
		chat, err := scanChat(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, chat)
	}
	if err := rows.Err(); err != nil {
		return nil, serror.New("list chats", err)
	}
	return result, nil
}

func (r *Repository) Delete(ctx context.Context, userID, id int64) error {
	const query = `
		DELETE FROM public.chat
		WHERE user_id = $1
		  AND id = $2
	`
	result, err := r.db.Exec(ctx, query, userID, id)
	if err != nil {
		return serror.New("delete chat", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func scanMessage(row pgx.Row) (models.Message, error) {
	var message models.Message
	if err := row.Scan(&message.ID, &message.ChatID, &message.Role, &message.Content, &message.CreatedAt, &message.UpdatedAt); err != nil {
		return models.Message{}, serror.New("read chat message", err)
	}
	return message, nil
}

// History loads the complete conversation for an AI request.
func (r *Repository) History(ctx context.Context, userID, id int64) (contracts.Messages, error) {
	return r.readMessages(ctx, userID, id, 0, 0)
}

func (r *Repository) Messages(ctx context.Context, userID, id, after int64, limit int) (contracts.Messages, error) {
	return r.readMessages(ctx, userID, id, after, limit)
}

func (r *Repository) readMessages(ctx context.Context, userID, id, after int64, limit int) (contracts.Messages, error) {
	const query = `
		SELECT m.id,
		       m.chat_id,
		       m.role,
		       m.content,
		       m.created_at,
		       m.updated_at
		FROM public.chat_message m
		JOIN public.chat c ON c.id = m.chat_id
		WHERE c.user_id = $1
		  AND c.id = $2
		  AND m.id > $3
		ORDER BY m.id
		LIMIT NULLIF($4, 0)
	`
	if _, err := r.Get(ctx, userID, id); err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, query, userID, id, after, limit)
	if err != nil {
		return nil, serror.New("list chat messages", err)
	}
	defer rows.Close()
	result := contracts.Messages{}
	for rows.Next() {
		message, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, message)
	}
	if err := rows.Err(); err != nil {
		return nil, serror.New("list chat messages", err)
	}
	return result, nil
}

// SaveTurn commits both messages only if no other turn changed the history.
func (r *Repository) SaveTurn(ctx context.Context, chat models.Chat, content, reply string) (contracts.Messages, error) {
	const updateQuery = `
		UPDATE public.chat
		SET revision = revision + 1
		WHERE id = $1
		  AND user_id = $2
		  AND revision = $3
	`
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, serror.New("begin chat turn", err)
	}
	defer tx.Rollback(ctx)
	result, err := tx.Exec(ctx, updateQuery, chat.ID, chat.UserID, chat.Revision)
	if err != nil {
		return nil, serror.New("update chat revision", err)
	}
	if result.RowsAffected() == 0 {
		const ownershipQuery = `
			SELECT ` + chatColumns + `
			FROM public.chat
			WHERE user_id = $1
			  AND id = $2
		`
		if _, err := scanChat(tx.QueryRow(ctx, ownershipQuery, chat.UserID, chat.ID)); err != nil {
			return nil, err
		}
		return nil, ErrConflict
	}
	const insertQuery = `
		INSERT INTO public.chat_message (chat_id, role, content)
		VALUES ($1, $2, $3)
		RETURNING id,
		          chat_id,
		          role,
		          content,
		          created_at,
		          updated_at
	`
	messages := contracts.Messages{}
	for _, value := range []struct{ role, content string }{{"user", content}, {"assistant", reply}} {
		message, err := scanMessage(tx.QueryRow(ctx, insertQuery, chat.ID, value.role, value.content))
		if err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, serror.New("commit chat turn", err)
	}
	return messages, nil
}
