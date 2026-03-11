package middlewares

import (
	"strconv"
	"templates/util"

	"github.com/gofiber/fiber/v2"
)

type CookieInterface interface {
	Cookie(c *fiber.Ctx) uint
}

type CookieStruct struct{}

func (cs *CookieStruct) Cookie(c *fiber.Ctx) uint {
	cookie := c.Cookies("jwt")
	ApplyJWT := util.ApplyJWTStruct{
		JWT: &util.JWTStruct{},
	}
	IdStr, err := ApplyJWT.JWT.ParseJwt(cookie)
	if err != nil {
		Id, _ := strconv.Atoi("0")
		return uint(Id)
	}
	Id, _ := strconv.Atoi(IdStr)
	return uint(Id)
}

type ApplyCookieStruct struct {
	CookieId CookieInterface
}

func (ac *ApplyCookieStruct) Cookie(c *fiber.Ctx) uint {
	return ac.CookieId.Cookie(c)
}
