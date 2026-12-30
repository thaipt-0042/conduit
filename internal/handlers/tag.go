package handlers

import (
	"github.com/labstack/echo/v5"

	"github.com/thaipt-0042/conduit/internal/repository"
)

type TagHandler struct {
	tags *repository.TagRepository
}

func NewTagHandler(tags *repository.TagRepository) *TagHandler {
	return &TagHandler{tags: tags}
}

// List xử lý GET /api/tags.
func (h *TagHandler) List(c *echo.Context) error {
	return notImplemented(c)
}
