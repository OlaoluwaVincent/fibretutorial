package server

import (
	"github.com/gofiber/fiber/v2"
	moduleProduct "github.com/olaoluwavincent/fibre-tutorial/modules/product"
	moduleUser "github.com/olaoluwavincent/fibre-tutorial/modules/userModule"
)

type Server struct {
	App *fiber.App
}

func NewServer() *Server {
	// === USER MODULE ===
	userModule := moduleUser.NewModule()
	productModule := moduleProduct.NewModule()

	// === FIBER APP ===
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// === REGISTER ROUTES ===
	registerRoutes(app, userModule.Handler, productModule.Handler)

	return &Server{App: app}
}
