package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/mehmetfdogan/mfdexchange/internal/auth"
	"github.com/mehmetfdogan/mfdexchange/user"
)

type RoleResolveMiddleware struct {
	authSvc auth.Service
	userSvc user.Service
}

func NewRoleResolveMiddleware(
	authSvc auth.Service,
	userSvc user.Service,
) *RoleResolveMiddleware {
	return &RoleResolveMiddleware{authSvc, userSvc}
}

func (r *RoleResolveMiddleware) Resolve() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := ""
		authHeader := c.Get("Authorization")
		if authHeader != "" {
			token = strings.TrimPrefix(authHeader, "Bearer ")
		}

		if token == "" {
			c.Locals(UserDataContextKey, nil)
			return c.Next()
		}

		authUser, err := r.authSvc.ValidateSession(c.Context(), token)
		if err != nil {
			c.Locals(UserDataContextKey, nil)
			return c.Next()
		}

		userData, err := r.userSvc.GetUserByEmail(c.Context(), authUser.Email)
		if err != nil {
			c.Locals(UserDataContextKey, nil)
			return c.Next()
		}

		c.Locals(UserDataContextKey, userData)
		c.Locals(SessionTokenContextKey, token)

		return c.Next()
	}
}
