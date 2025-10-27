package entity

type User struct {
	ID            uint   `gorm:"primary_key"`
	Name          string `gorm:"type:varchar(30);not null"`
	Email         string `gorm:"type:varchar(50);not null"`
	Password      string `gorm:"type:varchar(100);not null"`
	Posts         []Post `gorm:"foreignKey:UserID"` // 一个用户有多篇文章
	CommentsCount int    `gorm:"type:int;default:0"`
}
