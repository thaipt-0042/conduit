package models

import "time"

// Article không dùng gorm.Model để tránh soft delete: bài đã xóa mềm vẫn giữ
// slug trong unique index, khiến không tạo lại được bài cùng slug.
type Article struct {
	ID          uint   `gorm:"primaryKey"`
	Slug        string `gorm:"uniqueIndex;not null"`
	Title       string `gorm:"not null"`
	Description string `gorm:"not null"`
	Body        string `gorm:"not null"`
	AuthorID    uint   `gorm:"index;not null"`
	Author      User
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
