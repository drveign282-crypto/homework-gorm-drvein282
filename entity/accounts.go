package entity

type Accounts struct {
	ID      uint    `gorm:"primary_key"`
	Balance float64 `gorm:"type:decimal(10,2);not null"`
}
