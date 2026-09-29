package entity

import "time"

type RoomType string

const (
	RoomTypeDefault RoomType = "default"
	RoomTypeGroup   RoomType = "group"
)

type Room struct {
	ID        int64        `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string       `gorm:"column:name"`
	Slug      string       `gorm:"column:slug"`
	Type      RoomType     `gorm:"column:type"`
	CreatedBy *int64       `gorm:"column:created_by"`
	CreatedAt time.Time    `gorm:"column:created_at"`
	Creator   *User        `gorm:"foreignKey:CreatedBy;references:ID"`
	Members   []RoomMember `gorm:"foreignKey:RoomID"`
	Messages  []Message    `gorm:"foreignKey:RoomID"`
}

func (Room) TableName() string { return "rooms" }
