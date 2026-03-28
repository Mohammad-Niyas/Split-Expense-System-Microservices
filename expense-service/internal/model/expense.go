package model

import "time"

type Expense struct {
	ID          string  `gorm:"primaryKey"`
	GroupID     string  `gorm:"column:group_id"`
	PaidBy      string  `gorm:"column:paid_by"`
	TotalAmount float64 `gorm:"column:total_amount"`
	Description string
	CreatedAt   time.Time `gorm:"column:created_at"`
}

type Balance struct {
	GroupID  string `gorm:"primaryKey"`
	FromUser string `gorm:"primaryKey;column:from_user"`
	ToUser   string `gorm:"primaryKey;column:to_user"`
	Amount   float64
}
