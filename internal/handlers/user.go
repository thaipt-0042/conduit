package handlers

import (
	"github.com/labstack/echo/v5"

	"github.com/thaipt-0042/conduit/internal/repository"
)

type UserHandler struct {
	users *repository.UserRepository
}

func NewUserHandler(users *repository.UserRepository) *UserHandler {
	return &UserHandler{users: users}
}

// Register xử lý POST /api/users.
func (h *UserHandler) Register(c *echo.Context) error {
	return notImplemented(c)
}

// Login xử lý POST /api/users/login.
func (h *UserHandler) Login(c *echo.Context) error {
	return notImplemented(c)
}
