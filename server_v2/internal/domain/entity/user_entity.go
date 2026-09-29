package entity

import "time"

type UserRole string

const (
	UserRoleUser  UserRole = "user"
	UserRoleAdmin UserRole = "admin"
)

type User struct {
	ID           int64        `gorm:"column:id;primaryKey;autoIncrement"`
	Username     string       `gorm:"column:username"`
	PasswordHash string       `gorm:"column:password_hash"`
	Role         UserRole     `gorm:"column:role"`
	CreatedAt    time.Time    `gorm:"column:created_at"`
	Sessions     []Session    `gorm:"foreignKey:UserID"`
	RoomMembers  []RoomMember `gorm:"foreignKey:UserID"`
}

func (User) TableName() string { return "users" }
