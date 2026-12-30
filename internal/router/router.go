// Package router khai báo toàn bộ route của ứng dụng.
package router

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/thaipt-0042/conduit/internal/handlers"
)

type Handlers struct {
	User    *handlers.UserHandler
	Article *handlers.ArticleHandler
	Tag     *handlers.TagHandler
}

// New tạo Echo instance với đầy đủ route.
func New(h Handlers) *echo.Echo {
	e := echo.New()

	api := e.Group("/api")
	api.GET("/ping", ping)

	api.POST("/users", h.User.Register)
	api.POST("/users/login", h.User.Login)

	api.GET("/articles", h.Article.List)
	api.GET("/articles/:slug", h.Article.Get)

	api.GET("/tags", h.Tag.List)

	return e
}

func ping(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
}
