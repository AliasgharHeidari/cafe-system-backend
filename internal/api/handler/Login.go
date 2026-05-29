package handler

import (
	"cafe/internal/model"
	"cafe/internal/service"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func Login(c *fiber.Ctx) error {

	var loginInput model.LoginRequest

	err := c.BodyParser(&loginInput)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	token, err := service.Login(loginInput)
	if errors.Is(err, service.InternalErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "unexpected error, please try again in a while",
		})
	}
	if errors.Is(err, service.ShortUsernameErr) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "username must be atleast 5 charecters",
		})
	}
	if errors.Is(err, service.ShortPasswordErr) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "password must be atleast 8 charecters",
		})
	}

	if errors.Is(err, service.InvalidCredentialsErr) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid username or password",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "credentials accepted",
		"token":   token,
	})

}
