package entity

import "gorm.io/gorm"

type Student struct {
	ID    uint   `gorm:"primary_key"`
	Name  string `gorm:"type:varchar(30);not null"`
	Age   uint8  `gorm:"type:tinyint(3);not null"`
	Grade string `gorm:"type:varchar(50);not null"`
}

// 新增记录
func Add(student Student, db *gorm.DB) {
	db.Create(&student)
}

// 编写SQL语句删除 students 表中年龄小于 15 岁的学生记录。
func Delete(student Student, db *gorm.DB) {
	db.Model(&Student{}).Where("age < ?", student.Age).Delete(&Student{})
}

// 将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"
func Update(student Student, db *gorm.DB) {

	db.Model(&Student{}).Where("name = ?", student.Name).Update("grade", student.Grade)
}

// 查询表中所有年龄大于 18 岁的学生
func Query(student Student, db *gorm.DB) []Student {
	var students []Student
	db.Where("age > ?", student.Age).Find(&students)
	return students
}
