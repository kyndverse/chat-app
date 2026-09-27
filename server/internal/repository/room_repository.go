package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepository struct {
	db *pgxpool.Pool
}

func NewRoomRepository(db *pgxpool.Pool) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) EnsureRoom(ctx context.Context, name string) (int64, error) {
	const query = `
		INSERT INTO rooms (name)
		VALUES ($1)
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id
	`

	var roomID int64
	err := r.db.QueryRow(ctx, query, name).Scan(&roomID)
	if err != nil {
		return 0, fmt.Errorf("ensure room: %w", err)
	}
	return roomID, nil
}
