package entity

import "time"

type Message struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement"`
	RoomID       int64     `gorm:"column:room_id"`
	SenderUserID int64     `gorm:"column:sender_user_id"`
	Content      string    `gorm:"column:content"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	Room         Room      `gorm:"foreignKey:RoomID;references:ID"`
	Sender       User      `gorm:"foreignKey:SenderUserID;references:ID"`
}

func (Message) TableName() string { return "messages" }
