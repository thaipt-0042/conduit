package handlers

import (
	"github.com/labstack/echo/v5"

	"github.com/thaipt-0042/conduit/internal/repository"
)

type ArticleHandler struct {
	articles *repository.ArticleRepository
}

func NewArticleHandler(articles *repository.ArticleRepository) *ArticleHandler {
	return &ArticleHandler{articles: articles}
}

// List xử lý GET /api/articles.
func (h *ArticleHandler) List(c *echo.Context) error {
	return notImplemented(c)
}

// Get xử lý GET /api/articles/:slug.
func (h *ArticleHandler) Get(c *echo.Context) error {
	c.Logger().Info("get article", "slug", c.Param("slug"))
	return notImplemented(c)
}
