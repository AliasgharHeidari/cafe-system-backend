package handler

import (
	"cafe/internal/service"
	"errors"

	"github.com/gofiber/fiber/v2"
)

func GetAllProduct(c *fiber.Ctx) error {
	product, err := service.GetAllProduct()
	if errors.Is(err, service.InternalErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error, please try again later",
		})
	}

	return c.Status(fiber.StatusOK).JSON(product)

}
