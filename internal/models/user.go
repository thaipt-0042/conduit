// Package models chứa các struct GORM ánh xạ bảng trong DB.
package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;not null"`
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"` // lưu hash, không lưu plaintext
	Bio      string
	Image    string
}
