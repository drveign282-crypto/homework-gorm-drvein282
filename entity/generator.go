package entity

import "gorm.io/gorm"

func Run(db *gorm.DB) {
	db.AutoMigrate(&Student{})
	db.AutoMigrate(&Accounts{})
	db.AutoMigrate(&Transactions{})
	db.AutoMigrate(&Employees{})
	db.AutoMigrate(&Books{})
	db.AutoMigrate(&User{})
	db.AutoMigrate(&Post{})
	db.AutoMigrate(&Comment{})
}
