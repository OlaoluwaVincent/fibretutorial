package server

import (
	"github.com/gofiber/fiber/v2"
	productModule "github.com/olaoluwavincent/fibre-tutorial/modules/product"
	"github.com/olaoluwavincent/fibre-tutorial/modules/userModule"
)

func registerRoutes(app *fiber.App, userHandler *userModule.UserHandler, productHandler *productModule.ProductHandler) {
	v1 := app.Group("/api/v1")

	// User routes
	v1.Get("/users/:id", userHandler.GetUser)

	// Product routes
	v1.Get("/products", productHandler.ListProducts)
}
