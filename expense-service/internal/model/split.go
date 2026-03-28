package model

type Split struct {
	ID          string  `gorm:"primaryKey"`
	ExpenseID   string  `gorm:"column:expense_id"`
	UserID      string  `gorm:"column:user_id"`
	ShareAmount float64 `gorm:"column:share_amount"`
}
