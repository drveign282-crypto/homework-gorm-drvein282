package entity

type Employees struct {
	ID         uint   `gorm:"primary_key"`
	Name       string `gorm:"type:varchar(30);not null"`
	Salary     uint   `gorm:"type:int(10);not null"`
	Department string `gorm:"type:varchar(50);not null"`
}
