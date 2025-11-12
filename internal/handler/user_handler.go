package handler

import (
	"github.com/gofiber/fiber/v2"
	"backend-dev/internal/models"
	"backend-dev/internal/repository"
	"time"
	"fmt"
)

type UserHandler struct {
	repo *repository.UserRepository
}

func NewUserHandler(repo *repository.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}


func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var user models.User
	fmt.Println("Context:", c)
	// my context is #0000000100000001 - 127.0.0.1:3000 <-> 127.0.0.1:47406 - POST http://localhost:3000/users

	//parse the body from context
	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON",
		})
	}

	//create the user in the database
	err := h.repo.CreateUser(&user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "cannot create user",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "user created successfully",
		"user":    user,
	})
}


func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	return age
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id := c.Params("id")
	user, err := h.repo.GetUser(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "cannot fetch user",
		})
	}
	// create a new json to return the user with dob, age cant be assigned to user type
	userJson := struct {
		ID   int       `json:"id"`
		Name string    `json:"name"`
		Dob  time.Time `json:"dob"`
		Age  int       `json:"age"`
	}{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob,
		Age:  calculateAge(user.Dob),
	}
	return c.JSON(userJson)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	
	//parse the body from context
	if err := c.BodyParser(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "cannot parse JSON",
		})
	}

	err := h.repo.UpdateUser(id, &user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "cannot update user",
		})
	}
	user_ret, err := h.repo.GetUser(id)
	return c.JSON(fiber.Map{
		"message": "user updated successfully",
		"user":    user_ret,
	})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	err := h.repo.DeleteUser(id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "cannot delete user",
		})
	}

	return c.JSON(fiber.Map{
		"message": "user deleted successfully",
	})
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	users, err := h.repo.ListUsers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "cannot fetch users",
		})
	}
	return c.JSON(users)
}