// Package handlers nhận request, gọi repository và trả JSON.
package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// notImplemented là response tạm cho các endpoint chưa hiện thực.
func notImplemented(c *echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]any{
		"errors": map[string][]string{"body": {"not implemented"}},
	})
}
