package model

type Group struct {
	ID        string `gorm:"primaryKey"`
	Name      string
	CreatedBy string `gorm:"column:created_by"`
}
