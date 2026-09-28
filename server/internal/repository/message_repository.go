package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kyndverse/chat-api/internal/model"
)

type MessageRepository struct {
	db *pgxpool.Pool
}

func NewMessageRepository(db *pgxpool.Pool) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) CreateMessage(ctx context.Context, roomID int64, userID int64, content string) (*model.StoredMessage, error) {
	const query = `
		WITH inserted AS (
			INSERT INTO messages (
				room_id,
				sender_user_id,
				content
			)
			VALUES ($1, $2, $3)
			RETURNING
				id,
				room_id,
				sender_user_id,
				content,
				created_at
		)
		SELECT
			i.id,
			i.room_id,
			i.sender_user_id,
			u.username,
			i.content,
			i.created_at
		FROM inserted i
		JOIN users u
			ON u.id = i.sender_user_id
	`

	message := &model.StoredMessage{}

	err := r.db.QueryRow(
		ctx,
		query,
		roomID,
		userID,
		content,
	).Scan(
		&message.ID,
		&message.RoomID,
		&message.SenderUserID,
		&message.SenderUsername,
		&message.Content,
		&message.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"create message: %w",
			err,
		)
	}

	return message, nil
}

func (r *MessageRepository) ListMessages(ctx context.Context, roomName string, limit int) ([]model.StoredMessage, error) {
	const query = `
		SELECT
			id,
			room_id,
			sender_user_id,
			username,
			content,
			created_at
		FROM (
			SELECT
				m.id,
				m.room_id,
				m.sender_user_id,
				u.username,
				m.content,
				m.created_at
			FROM messages m

			JOIN rooms r
				ON r.id = m.room_id

			JOIN users u
				ON u.id = m.sender_user_id

			WHERE r.name = $1

			ORDER BY
				m.created_at DESC,
				m.id DESC

			LIMIT $2
		) recent_messages

		ORDER BY
			created_at ASC,
			id ASC
	`

	rows, err := r.db.Query(
		ctx,
		query,
		roomName,
		limit,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"list messages: %w",
			err,
		)
	}

	defer rows.Close()

	messages := make([]model.StoredMessage, 0)

	for rows.Next() {
		var message model.StoredMessage

		if err := rows.Scan(
			&message.ID,
			&message.RoomID,
			&message.SenderUserID,
			&message.SenderUsername,
			&message.Content,
			&message.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf(
				"scan message: %w",
				err,
			)
		}

		messages = append(
			messages,
			message,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate messages: %w",
			err,
		)
	}

	return messages, nil
}
