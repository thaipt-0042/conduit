// Package repository là nơi duy nhất truy vấn DB, không biết gì về HTTP.
package repository

import "gorm.io/gorm"

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}
