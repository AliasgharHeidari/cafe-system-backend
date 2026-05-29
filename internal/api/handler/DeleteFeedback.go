package handler

import (
	"cafe/internal/service"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func DeleteFeedback(c *fiber.Ctx) error {
	input := c.Params("feedbackId")

	err := service.DeleteFeedback(input)
	if errors.Is(err, service.InternalErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error, pleasy try again later",
		})
	}
	if errors.Is(err, service.NotfoundErr) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "could not find feedback",
		})
	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"message": "feedback has been removed successfully",
	})

}
