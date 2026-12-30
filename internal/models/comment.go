package models

import "time"

type Comment struct {
	ID        uint    `gorm:"primaryKey"`
	Body      string  `gorm:"not null"`
	ArticleID uint    `gorm:"index;not null"`
	Article   Article `gorm:"constraint:OnDelete:CASCADE"`
	AuthorID  uint    `gorm:"index;not null"`
	Author    User
	CreatedAt time.Time
	UpdatedAt time.Time
}
