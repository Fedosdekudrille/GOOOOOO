package handlers

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"net/http"
)

type User struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

func SendPage(c echo.Context) error {
	cookie := http.Cookie{}
	cookie.Name = "PositiveSocialRating"
	cookie.Value = "true"
	c.SetCookie(&cookie)
	c.Response().Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Response().Header().Set("Pragma", "no-cache")
	c.Response().Header().Set("Expires", "0")
	return c.File("static/main/page.html")
}

func Send404(err error, c echo.Context) {
	if err.(*echo.HTTPError).Code == 404 {
		if err := c.File("static/errors/404.html"); err != nil {
			panic(err.Error())
		}
	}
}

func FormResponse(c echo.Context) error {
	for _, cookie := range c.Cookies() {
		fmt.Println(cookie.Name + " " + cookie.Value)
	}
	u := User{}
	if err := c.Bind(&u); err != nil {
		return c.JSON(400, u)
	}
	if u.Id == 0 {
		u.Name = "Found"
		return c.JSON(200, u)
	}
	return c.JSON(404, u)
}
