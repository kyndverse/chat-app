package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StoredMessage struct {
	ID             int64     `json:"id"`
	RoomID         int64     `json:"-"`
	SenderUsername string    `json:"username"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

type MessageRepository struct {
	db *pgxpool.Pool
}

func NewMessageRepository(db *pgxpool.Pool) *MessageRepository {
	return &MessageRepository{
		db: db,
	}
}

func (r *MessageRepository) EnsureRoom(ctx context.Context, name string) (int64, error) {
	const query = `
		INSERT INTO rooms (name)
		VALUES ($1)
		ON CONFLICT (name)
		DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`

	var roomID int64

	err := r.db.QueryRow(
		ctx,
		query,
		name,
	).Scan(&roomID)

	if err != nil {
		return 0, fmt.Errorf("ensure room: %w", err)
	}

	return roomID, nil
}

func (r *MessageRepository) CreateMessage(
	ctx context.Context,
	roomID int64,
	username string,
	content string,
) (*StoredMessage, error) {
	const query = `
		INSERT INTO messages (
			room_id,
			sender_username,
			content
		)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			room_id,
			sender_username,
			content,
			created_at
	`

	message := &StoredMessage{}

	err := r.db.QueryRow(
		ctx,
		query,
		roomID,
		username,
		content,
	).Scan(
		&message.ID,
		&message.RoomID,
		&message.SenderUsername,
		&message.Content,
		&message.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create message: %w", err)
	}

	return message, nil
}

func (r *MessageRepository) ListMessages(
	ctx context.Context,
	roomName string,
	limit int,
) ([]StoredMessage, error) {
	const query = `
		SELECT
			id,
			room_id,
			sender_username,
			content,
			created_at
		FROM (
			SELECT
				m.id,
				m.room_id,
				m.sender_username,
				m.content,
				m.created_at
			FROM messages m
			JOIN rooms r ON r.id = m.room_id
			WHERE r.name = $1
			ORDER BY m.created_at DESC, m.id DESC
			LIMIT $2
		) recent_messages
		ORDER BY created_at ASC, id ASC
	`

	rows, err := r.db.Query(
		ctx,
		query,
		roomName,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	messages := make([]StoredMessage, 0)

	for rows.Next() {
		var message StoredMessage

		if err := rows.Scan(
			&message.ID,
			&message.RoomID,
			&message.SenderUsername,
			&message.Content,
			&message.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}

		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}

	return messages, nil
}
