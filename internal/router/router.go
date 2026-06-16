// Package router wires HTTP routes to handlers.
package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/handler"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/middleware"
	"go.uber.org/zap"
)

// Setup registers global middleware and all routes on the Fiber app.
func Setup(app *fiber.App, h *handler.UserHandler, logger *zap.Logger) {
	// Global middleware.
	app.Use(middleware.RequestID())
	app.Use(middleware.ZapLogger(logger))

	// Health check — useful for Docker/K8s readiness probes.
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// User routes.
	users := app.Group("/users")
	users.Post("/", h.CreateUser)
	users.Get("/", h.ListUsers)
	users.Get("/:id", h.GetUser)
	users.Put("/:id", h.UpdateUser)
	users.Delete("/:id", h.DeleteUser)
}
