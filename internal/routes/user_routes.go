package routes

import (
	"github.com/gofiber/fiber/v2"
	"backend-dev/internal/handler"
)

func RegisterUserRoutes(app *fiber.App, handler *handler.UserHandler) {
	app.Post("/users", handler.CreateUser)
	app.Get("/users/:id", handler.GetUser)
	app.Put("/users/:id", handler.UpdateUser)
	app.Delete("/users/:id", handler.DeleteUser)
	app.Get("/users", handler.ListUsers)
}