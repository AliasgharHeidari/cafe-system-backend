package handler

import "github.com/gofiber/fiber/v2"

func GetPanelMenu(c *fiber.Ctx) error {
	menu := []map[string]string{
		{
			"title": "Products",
			"path":  "/panel/products",
		},
		{
			"title": "feedback",
			"path":  "/panel/feedback",
		},
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"items": menu,
	})

}
