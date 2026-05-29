package handler

import (
	"cafe/internal/service"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func GetAllFeedback(c *fiber.Ctx) error {

	feedback, err := service.GetAllFeedback()
	if errors.Is(err, service.InternalErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "interlan server error, please rey again later",
		})
	}

	return c.Status(fiber.StatusOK).JSON(feedback)

}
