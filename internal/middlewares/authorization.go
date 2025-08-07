package middlewares

import (
	"pay-roll/internal/dto/response"
	"pay-roll/internal/utils"

	"github.com/gofiber/fiber/v2"
)

func RoleMiddleWare(allowedRole ...int) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		employer, ok := ctx.Locals("employee").(response.ResLogin)
		if !ok {
			return utils.ErrUnauthorized
		}
		if employer.ResRole.Id == 1 {
			return ctx.Next()
		}
		for _, roleId := range allowedRole {
			if roleId == employer.ResRole.Id {
				return ctx.Next()
			}
			// fmt.Println("role id", roleId, "my role id", employer.Id)
		}

		return utils.ErrForbidden
	}
}
