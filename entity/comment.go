package entity

import "gorm.io/gorm"

type Comment struct {
	ID      uint   `gorm:"primary_key"`
	Content string `gorm:"type:text;not null"`
	PostID  uint   `gorm:"not null"`
	Post    Post   // 评论所属文章
}

// 为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。
func (comment *Comment) AfterDelete(db *gorm.DB) (err error) {
	var count int64
	db.Model(&Comment{}).Where("post_id = ?", comment.PostID).Count(&count)
	if count == 0 {
		db.Model(&Post{}).Where("id = ?", comment.PostID).Update("status", "无评论")
		return db.Model(&Post{}).Where("id = ?", comment.PostID).Error
	}
	return
}
