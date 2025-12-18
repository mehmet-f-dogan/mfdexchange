package handlers

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/mehmetfdogan/mfdexchange/internal/api/middleware"
	"github.com/mehmetfdogan/mfdexchange/internal/auth"
	"github.com/mehmetfdogan/mfdexchange/internal/blockchain/wallet"
	"github.com/mehmetfdogan/mfdexchange/internal/ledger"
	"github.com/mehmetfdogan/mfdexchange/user"
)

type AuthHandler struct {
	authService   auth.Service
	userService   user.Service
	walletService *wallet.Service
	repo          *ledger.Repo
}

func NewAuthHandler(authService auth.Service, userService user.Service, walletService *wallet.Service, repo *ledger.Repo) *AuthHandler {
	return &AuthHandler{authService, userService, walletService, repo}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	return h.loginAndReturnCredentials(c, body.Email, body.Password, nil)
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	return h.authService.Logout(c.Context(), c.Locals(middleware.SessionTokenContextKey).(string))
}

func (h *AuthHandler) Register(c *fiber.Ctx, hook func(context.Context, *user.User) error) error {
	var body struct {
		Email    string  `json:"email"`
		Password string  `json:"password"`
		Role     *string `json:"role,omitempty"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	_, err := h.authService.Register(c.Context(), body.Email, body.Password)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	role := ""
	if body.Role != nil {
		role = *body.Role
	} else {
		role = string(user.USER)
	}

	user, err := h.userService.CreateUser(c.Context(), body.Email, user.Role(role), []string{})
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	err = hook(c.Context(), user)
	if err != nil {
		return err
	}

	return h.loginAndReturnCredentials(c, body.Email, body.Password, user)
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	user := c.Locals(middleware.UserDataContextKey).(*user.User)
	return c.JSON(user)
}

func (h *AuthHandler) loginAndReturnCredentials(c *fiber.Ctx, email, password string, user *user.User) error {
	token, err := h.authService.Login(c.Context(), email, password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	if user == nil {
		user, err = h.userService.GetUserByEmail(c.Context(), email)
		if err != nil {
			return c.SendStatus(fiber.StatusInternalServerError)
		}
	}

	return c.JSON(fiber.Map{
		"token": token,
		"id":    user.ID,
		"role":  user.Role,
	})
}
