package entity

type Books struct {
	ID     uint   `gorm:"primary_key"`
	Title  string `gorm:"type:varchar(100);not null"`
	Author string `gorm:"type:varchar(30);not null"`
	Price  uint8  `gorm:"type:tinyint(3);not null"`
}
