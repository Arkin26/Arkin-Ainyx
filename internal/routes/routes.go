package routes

import (
	"ainyx/internal/handler"
	"ainyx/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func Register(app *fiber.App, userHandler *handler.UserHandler, log *zap.Logger) {
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(log))

	users := app.Group("/users")
	users.Post("/", userHandler.Create)
	users.Get("/", userHandler.List)
	users.Get("/:id", userHandler.GetByID)
	users.Put("/:id", userHandler.Update)
	users.Delete("/:id", userHandler.Delete)
}
