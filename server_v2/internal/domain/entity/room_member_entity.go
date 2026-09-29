package entity

import "time"

type RoomMemberRole string

const (
	RoomMemberRoleOwner  RoomMemberRole = "owner"
	RoomMemberRoleAdmin  RoomMemberRole = "admin"
	RoomMemberRoleMember RoomMemberRole = "member"
)

type RoomMember struct {
	RoomID   int64          `gorm:"column:room_id;primaryKey;autoIncrement:false"`
	UserID   int64          `gorm:"column:user_id;primaryKey;autoIncrement:false"`
	Role     RoomMemberRole `gorm:"column:role"`
	JoinedAt time.Time      `gorm:"column:joined_at"`
	Room     Room           `gorm:"foreignKey:RoomID;references:ID"`
	User     User           `gorm:"foreignKey:UserID;references:ID"`
}

func (RoomMember) TableName() string { return "room_members" }
