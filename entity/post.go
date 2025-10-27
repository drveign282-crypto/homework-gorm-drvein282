package entity

import "gorm.io/gorm"

type Post struct {
	ID      uint   `gorm:"primary_key"`
	Title   string `gorm:"type:varchar(100);not null"`
	Content string `gorm:"type:text;not null"`
	// 评论状态，字符串
	Status   string `gorm:"type:varchar(30);not null"`
	UserID   uint   `gorm:"not null"`
	User     User
	Comments []Comment `gorm:"foreignKey:PostID"` // 一篇文章有多个评论
}

// 为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
func (post *Post) AfterCreate(tx *gorm.DB) (err error) {
	return tx.Model(&User{}).Where("id = ?", post.UserID).Update("comments_count", gorm.Expr("comments_count + 1")).Error
}
