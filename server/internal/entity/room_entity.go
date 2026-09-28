package entity

import "time"

type Room struct {
	ID        int64
	Name      string
	Slug      string
	Type      string
	CreatedBy *int64
	CreatedAt time.Time
}
