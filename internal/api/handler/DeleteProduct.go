package handler

import (
	"cafe/internal/service"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func DeleteProduct(c *fiber.Ctx) error {

	input := c.Params("productId")

	err := service.DeleteProduct(input)
	if errors.Is(err, service.InternalErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error, please try again later",
		})
	}
	if errors.Is(err, service.NotfoundErr) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error" : "product not found",
		})
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"message": "product has been removed successfully",
	})
}
