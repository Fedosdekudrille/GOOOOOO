package main

import (
	"echo/server/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()

	e.Use(middleware.CORS())

	e.Static("/static", "static")

	e.GET("/", handlers.SendPage)
	//e.File("/page.js", "./static/main/page.js")

	e.POST("/users", handlers.FormResponse)

	e.HTTPErrorHandler = handlers.Send404

	if err := e.Start(":5000"); err != nil {
		panic(err.Error())
	}
}
