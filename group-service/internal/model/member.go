package model

type GroupMember struct {
	ID          string `gorm:"primaryKey"`
	GroupID     string
	UserID      string
	MemberEmail string
}
