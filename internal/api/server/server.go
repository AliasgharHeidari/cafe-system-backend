package server

import (
	"cafe/config"
	"cafe/internal/api/handler"
	"cafe/internal/api/middleware"

	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/gofiber/fiber/v2"
)

func Start(cfg config.ServerConfig) {

	app := fiber.New()

	app.Use(cors.New())

	app.Use(logger.New())

	// client
	app.Get("/product", handler.GetAllProduct)
	app.Post("/feedback", handler.FeedBack)

	// admin login
	auth := app.Group("/auth")
	auth.Post("register", handler.Register)
	auth.Post("login", handler.Login)

	// management
	api := app.Group("/panel", middleware.Protected)
	api.Get("/menu", handler.GetPanelMenu)
	api.Get("/product", handler.GetAllProduct)
	api.Post("/product", handler.CreateProduct)
	api.Delete("/product/:productId", handler.DeleteProduct)
	api.Patch("/product/:productId", handler.ModifyProduct)
	api.Get("/feedback", handler.GetAllFeedback)
	api.Delete("/feedback/:feedbackId", handler.DeleteFeedback)

	app.Listen(cfg.Address())

}
