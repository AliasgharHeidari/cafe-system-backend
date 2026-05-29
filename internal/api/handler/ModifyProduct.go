package handler

import (
	"cafe/internal/model"
	"cafe/internal/service"
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
)

func ModifyProduct(c *fiber.Ctx) error {
	var input model.UpdateProductRequest
	productID := c.Params("productId")

	err := c.BodyParser(&input)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	err = service.ModifyProduct(productID, input)
	if errors.Is(err, service.InternalErr) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "internal server error, please try again later",
		})
	}
	if errors.Is(err, service.NotfoundErr) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "could not find product",
		})
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"message": "changes successfully applied",
	})
}
