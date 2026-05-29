package handler

import (
	"cafe/internal/model"
	"cafe/internal/service"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func Register(c *fiber.Ctx) error {
	var register model.RegisterInput

	err := c.BodyParser(&register)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	err = service.Register(register)
	if errors.Is(err, service.ShortUsernameErr) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "username must be atleast 5 charecter",
		})
	}

	if errors.Is(err, service.ShortPasswordErr) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "password must be atleast 8 charecter",
		})
	}

	if errors.Is(err, service.UserNameTakenErr) {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error" : "this username is taken",
		})
	}

	if errors.Is(err, service.InternalErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "account has been created successfully",
	})
}
