package main

import (
	"homework-gorm-drvein282/entity"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := "root:admin@tcp(127.0.0.1:3306)/blog?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	entity.Run(db)
	//entity.Add(entity.Student{Name: "李四", Age: 19, Grade: "二年级"}, db)
	// 将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"
	//entity.Update(entity.Student{Name: "张三", Grade: "四年级"}, db)
	// 删除 students 表中年龄小于 15 岁的学生记录。
	//entity.Delete(entity.Student{Age: 20}, db)
	// 查询 students 表中所有年龄大于 18 岁的学生信息
	//students := entity.Query(entity.Student{Age: 18}, db)
	//fmt.Println(students)

	//编写一个手动事务，实现从账户 A 向账户 B 转账 100 元的操作。
	//在事务中，需要先检查账户 A 的余额是否足够，如果足够则从账户 A 扣除 100 元，向账户 B 增加 100 元，并在 transactions 表中记录该笔转账信息。
	//如果余额不足，则回滚事务。
	//tx := db.Begin()
	//accountA := entity.Accounts{ID: 1}
	//db.First(&accountA)
	//if accountA.ID == 0 || accountA.Balance < 100 {
	//	fmt.Println("余额不足")
	//	tx.Rollback()
	//	return
	//} else {
	//	fmt.Println("余额充足")
	//	accountA.Balance -= 100
	//	db.Save(&accountA)
	//	accountB := entity.Accounts{ID: 2}
	//	db.First(&accountB)
	//	accountB.Balance += 100
	//	db.Save(&accountB)
	//	transactions := entity.Transactions{FromAccountID: accountA.ID, ToAccountID: accountB.ID, Amount: 100}
	//	db.Create(&transactions)
	//}

	// 使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中
	//emp := []entity.Employees{}
	//db.Where("department = ?", "技术部").Find(&emp)
	//fmt.Println(emp)
	// 查询 employees 表中工资最高的员工
	//emp2 := entity.Employees{}
	//db.Order("salary desc").First(&emp2)
	//fmt.Println(emp2)

	// 定义一个 Book 结构体，包含与 books 表对应的字段。
	//编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全。
	//books := []entity.Books{}
	//db.Where("price > ?", 90).Find(&books)
	//fmt.Println(books)

	// 使用Gorm查询某个用户发布的所有文章及文章对应的评论信息
	//user := entity.User{ID: 1}
	//db.Preload("Posts").Preload("Posts.Comments").First(&user)
	//fmt.Println(user.Name)
	//for _, post := range user.Posts {
	//	fmt.Println("标题：", post.Title)
	//	for _, comment := range post.Comments {
	//		fmt.Println("评论内容：", comment.Content)
	//	}
	//}

	//使用 Gorm查询评论数量最多的文章信息
	//post := entity.Post{}
	//err = db.Where("id = (?)",
	//	db.Model(&entity.Comment{}).
	//		Select("post_id").
	//		Group("post_id").
	//		Order("count(*) DESC").
	//		Limit(1)).
	//	First(&post).Error
	//
	//if err != nil {
	//	fmt.Println("未找到文章或查询出错:", err)
	//} else {
	//	fmt.Println("评论数量最多的文章：", post)
	//}

	// 按照题目写测试程序调试调用，钩子函数已经写好了。题目：为Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
	//db.Create(&entity.Post{Title: "测试文章", Content: "这是一个测试文章", UserID: 1})
	// 按照题目写测试程序调试调用，钩子函数已经写好了。题目：为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。
	db.Delete(&entity.Comment{ID: 2, PostID: 2})
}
