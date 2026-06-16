package main

import (
	"net/http"
	"os"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"o3o.ooo/file-transform/src/handler"
)

func main() {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	// Cap request bodies so a large upload can't exhaust memory; the whole
	// document is read into memory by the transform handler.
	e.Use(middleware.BodyLimit(10 << 20)) // 10 MiB

	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Hello, Echo!")
	})

	handler.Register(e)

	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}
