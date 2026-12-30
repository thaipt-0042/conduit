// Package router khai báo toàn bộ route của ứng dụng.
package router

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/thaipt-0042/conduit/internal/handlers"
)

type Handlers struct {
	User    *handlers.UserHandler
	Article *handlers.ArticleHandler
	Tag     *handlers.TagHandler
}

// New tạo Echo instance với đầy đủ middleware và route.
func New(h Handlers) *echo.Echo {
	e := echo.New()

	// Pre chạy trước khi router tìm route, nên /api/tags/ khớp được /api/tags.
	e.Pre(middleware.RemoveTrailingSlash())

	// Recover nằm trong RequestLogger để request bị panic vẫn được ghi log với status 500.
	e.Use(
		middleware.RequestID(),
		middleware.RequestLogger(),
		middleware.Recover(),
		middleware.CORS("*"),
	)

	api := e.Group("/api")
	api.GET("/ping", ping)

	api.POST("/users", h.User.Register)
	api.POST("/users/login", h.User.Login)

	api.GET("/articles", h.Article.List)
	api.GET("/articles/:slug", h.Article.Get)

	api.GET("/tags", h.Tag.List)

	// TODO: route tạm để thử Recover và graceful shutdown, xóa khi không cần nữa.
	api.GET("/panic", func(*echo.Context) error { panic("boom") })
	api.GET("/slow", slow)

	return e
}

func ping(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
}

// slow giả lập một request xử lý lâu.
func slow(c *echo.Context) error {
	time.Sleep(5 * time.Second)
	return c.JSON(http.StatusOK, map[string]string{"message": "done"})
}
