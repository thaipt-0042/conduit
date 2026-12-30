package main

import (
	"cmp"
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
)

func main() {
	e := echo.New()

	e.GET("/api/ping", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"message": "pong"})
	})

	if err := e.Start(":" + cmp.Or(os.Getenv("PORT"), "8080")); err != nil {
		e.Logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}
