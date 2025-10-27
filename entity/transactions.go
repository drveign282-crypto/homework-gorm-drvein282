package entity

type Transactions struct {
	ID uint `gorm:"primary_key"`
	// 转出站户ID
	FromAccountID uint `gorm:"not null"`
	// 转入账户ID
	ToAccountID uint `gorm:"not null"`
	// 转账金额
	Amount float64 `gorm:"type:decimal(10,2);not null"`
}
