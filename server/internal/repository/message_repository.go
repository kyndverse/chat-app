package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kyndverse/chat-api/internal/entity"
)

type MessageRepository struct {
	db *pgxpool.Pool
}

func NewMessageRepository(db *pgxpool.Pool) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) CreateMessage(ctx context.Context, roomID int64, username string, content string) (*entity.StoredMessage, error) {
	const query = `
		INSERT INTO messages (room_id, sender_username, content)
		VALUES ($1, $2, $3)
		RETURNING id, room_id, sender_username, content, created_at
	`

	msg := &entity.StoredMessage{}
	err := r.db.QueryRow(ctx, query, roomID, username, content).Scan(
		&msg.ID, &msg.RoomID, &msg.SenderUsername, &msg.Content, &msg.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create message: %w", err)
	}
	return msg, nil
}

func (r *MessageRepository) ListMessages(ctx context.Context, roomName string, limit int) ([]entity.StoredMessage, error) {
	const query = `
		SELECT id, room_id, sender_username, content, created_at
		FROM (
			SELECT m.id, m.room_id, m.sender_username, m.content, m.created_at
			FROM messages m
			JOIN rooms r ON r.id = m.room_id
			WHERE r.name = $1
			ORDER BY m.created_at DESC, m.id DESC
			LIMIT $2
		) recent_messages
		ORDER BY created_at ASC, id ASC
	`

	rows, err := r.db.Query(ctx, query, roomName, limit)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	messages := make([]entity.StoredMessage, 0)
	for rows.Next() {
		var msg entity.StoredMessage
		if err := rows.Scan(&msg.ID, &msg.RoomID, &msg.SenderUsername, &msg.Content, &msg.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		messages = append(messages, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}
	return messages, nil
}
