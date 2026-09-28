package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kyndverse/chat-api/internal/model"
)

var (
	ErrRoomAlreadyExists  = errors.New("room already exists")
	ErrRoomNotFound       = errors.New("room not found")
	ErrRoomMemberNotFound = errors.New("room member not found")
	ErrRoomMemberExists   = errors.New("room member already exists")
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

func (r *RoomRepository) ListForUser(ctx context.Context, userID int64) ([]model.Room, error) {
	const query = `
		SELECT
			r.id,
			r.name,
			r.slug,
			r.type,
			r.created_by,
			r.created_at
		FROM rooms r
		WHERE
			r.type = 'default'

			OR EXISTS (
				SELECT 1
				FROM room_members rm
				WHERE rm.room_id = r.id
				  AND rm.user_id = $1
			)

		ORDER BY
			CASE
				WHEN r.type = 'default'
				THEN 0
				ELSE 1
			END,
			r.name ASC
	`

	rows, err := r.db.Query(
		ctx,
		query,
		userID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"list rooms for user: %w",
			err,
		)
	}
	defer rows.Close()

	rooms := make([]model.Room, 0)

	for rows.Next() {
		var room model.Room

		if err := rows.Scan(
			&room.ID,
			&room.Name,
			&room.Slug,
			&room.Type,
			&room.CreatedBy,
			&room.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf(
				"scan room: %w",
				err,
			)
		}

		rooms = append(
			rooms,
			room,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate rooms: %w",
			err,
		)
	}

	return rooms, nil
}

func (r *RoomRepository) CreateGroup(
	ctx context.Context,
	name string,
	slug string,
	creatorID int64,
) (*model.Room, error) {
	tx, err := r.db.BeginTx(
		ctx,
		pgx.TxOptions{},
	)

	if err != nil {
		return nil, fmt.Errorf(
			"begin create room transaction: %w",
			err,
		)
	}

	defer tx.Rollback(ctx)

	room := &model.Room{}

	const createRoomQuery = `
		INSERT INTO rooms (
			name,
			slug,
			type,
			created_by
		)
		VALUES ($1, $2, 'group', $3)
		RETURNING
			id,
			name,
			slug,
			type,
			created_by,
			created_at
	`

	err = tx.QueryRow(
		ctx,
		createRoomQuery,
		name,
		slug,
		creatorID,
	).Scan(
		&room.ID,
		&room.Name,
		&room.Slug,
		&room.Type,
		&room.CreatedBy,
		&room.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" {
			return nil, ErrRoomAlreadyExists
		}

		return nil, fmt.Errorf(
			"create room: %w",
			err,
		)
	}

	const addOwnerQuery = `
		INSERT INTO room_members (
			room_id,
			user_id,
			role
		)
		VALUES ($1, $2, 'owner')
	`

	_, err = tx.Exec(
		ctx,
		addOwnerQuery,
		room.ID,
		creatorID,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"add room owner: %w",
			err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf(
			"commit create room transaction: %w",
			err,
		)
	}

	return room, nil
}

func (r *RoomRepository) FindByID(
	ctx context.Context,
	roomID int64,
) (*model.Room, error) {
	const query = `
		SELECT
			id,
			name,
			slug,
			type,
			created_by,
			created_at
		FROM rooms
		WHERE id = $1
	`

	room := &model.Room{}

	err := r.db.QueryRow(
		ctx,
		query,
		roomID,
	).Scan(
		&room.ID,
		&room.Name,
		&room.Slug,
		&room.Type,
		&room.CreatedBy,
		&room.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrRoomNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find room by id: %w",
			err,
		)
	}

	return room, nil
}

func (r *RoomRepository) FindMemberRole(ctx context.Context, roomID int64, userID int64,
) (model.RoomMemberRole, error) {
	const query = `
		SELECT role
		FROM room_members
		WHERE room_id = $1
		  AND user_id = $2
	`

	var role model.RoomMemberRole

	err := r.db.QueryRow(
		ctx,
		query,
		roomID,
		userID,
	).Scan(&role)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrRoomMemberNotFound
	}

	if err != nil {
		return "", fmt.Errorf(
			"find room member role: %w",
			err,
		)
	}

	return role, nil
}

func (r *RoomRepository) AddMember(
	ctx context.Context,
	roomID int64,
	userID int64,
	role model.RoomMemberRole,
) error {
	const query = `
		INSERT INTO room_members (
			room_id,
			user_id,
			role
		)
		VALUES ($1, $2, $3)
		ON CONFLICT (room_id, user_id)
		DO NOTHING
	`

	result, err := r.db.Exec(
		ctx,
		query,
		roomID,
		userID,
		role,
	)

	if err != nil {
		return fmt.Errorf(
			"add room member: %w",
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return ErrRoomMemberExists
	}

	return nil
}

func (r *RoomRepository) UserCanAccess(
	ctx context.Context,
	roomID int64,
	userID int64,
) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM rooms r
			WHERE r.id = $1
			  AND (
					r.type = 'default'

					OR EXISTS (
						SELECT 1
						FROM room_members rm
						WHERE rm.room_id = r.id
						  AND rm.user_id = $2
					)
			  )
		)
	`

	var allowed bool

	if err := r.db.QueryRow(
		ctx,
		query,
		roomID,
		userID,
	).Scan(&allowed); err != nil {
		return false, fmt.Errorf(
			"check room access: %w",
			err,
		)
	}

	return allowed, nil
}