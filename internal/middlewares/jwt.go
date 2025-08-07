package middlewares

import (
	"fmt"
	"net/http"
	"pay-roll/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func JwtValidation(SECRET_KEY string) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		token := ctx.Cookies("token")
		if token == "" {
			return utils.ErrInvalidToken
		}
		tokenStr, err := jwt.ParseWithClaims(token, &utils.JwtPayLoad{}, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Algoritma tanda tangan tidak valid")
			}
			return []byte(SECRET_KEY), nil
		})
		if err != nil || !tokenStr.Valid {
			fmt.Println(err.Error())
			fmt.Println(tokenStr.Valid)
			return utils.ErrInvalidParseToken
		}
		claims, ok := tokenStr.Claims.(*utils.JwtPayLoad)
		if !ok {
			return utils.NewErrUtil(http.StatusUnauthorized, utils.UnauthorizedStr, "error claims")
		}
		ctx.Locals("employee", claims.ResLogin)
		return ctx.Next()
	}
}

// func TokenValidation(tokenUtil *utils.TokenUtil) fiber.Handler {
// 	return func(ctx *fiber.Ctx) error {
// 		tokenStr := ctx.Cookies("token")
// 		if tokenStr == "" {
// 			return utils.ErrInvalidToken
// 		}
// 		fmt.Println("token", tokenStr)
// 		employee, err := tokenUtil.ParseToken(tokenStr)
// 		if err != nil {
// 			return err
// 		}
// 		fmt.Println("lewat sini")
// 		ctx.Locals("employee", employee)
// 		return ctx.Next()
// 	}
// }
