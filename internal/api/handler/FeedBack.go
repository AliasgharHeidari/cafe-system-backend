package handler

import (
	"cafe/internal/model"
	"cafe/internal/service"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func FeedBack(c *fiber.Ctx) error {
	var feedback model.Feedback

	err := c.BodyParser(&feedback)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	err = service.FeedBack(feedback)
	if errors.Is(err, service.InternalErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error",
		})
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"message": "thank you for your feedback",
	})

}
