package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mehmetfdogan/mfdexchange/user"
)

type RoleLimitMiddleware struct{}

func NewRoleLimitMiddleware() *RoleLimitMiddleware { return &RoleLimitMiddleware{} }

func (r *RoleLimitMiddleware) Limit(acceptedRoles []user.Role) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userDataResolved := c.Locals(UserDataContextKey)
		if userDataResolved == nil {
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		userData := userDataResolved.(*user.User)

		if userData == nil {
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		for _, role := range acceptedRoles {
			if role == userData.Role {
				return c.Next()
			}
		}

		return c.SendStatus(fiber.StatusUnauthorized)
	}
}
