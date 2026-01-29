package user

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
	useruc "github.com/raventowork0211/landmindAI/internal/usecase/user_uc"
)

type UserHandler struct {
	userUC useruc.UserUC
}

func NewUserHandler(userUC useruc.UserUC) UserHandler {
	return UserHandler{
		userUC: userUC,
	}
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user (Admin)
// @Tags users
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param user body model.CreateUserReq true "User Input"
// @Success 201 {object} model.CreateUserResp
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /users [post]
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req model.CreateUserReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx := c.Context()
	res, err := h.userUC.CreateUser(ctx, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}

// GetUser godoc
// @Summary Get a user
// @Description Get a user by username
// @Tags users
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} model.User
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /users/{username} [get]
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	username := c.Params("username")
	if username == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "username required"})
	}
	ctx := c.Context()
	user, err := h.userUC.GetUser(ctx, model.GetUserReq{Username: username})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(user)
}

// ListUsers godoc
// @Summary List users
// @Description List all users
// @Tags users
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Success 200 {array} model.User
// @Failure 500 {object} string
// @Router /users [get]
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	ctx := c.Context()
	// Pagination params can be extracted from query if supported
	users, err := h.userUC.ListUsers(ctx, model.ListUserReq{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(users)
}

// UpdateUser godoc
// @Summary Update a user
// @Description Update a user by username
// @Tags users
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Param user body model.UpdateUserReq true "User Input"
// @Success 200 {object} model.User
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /users/{username} [put]
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	username := c.Params("username")
	if username == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "username required"})
	}
	var req model.UpdateUserReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.Username = username

	ctx := c.Context()
	user, err := h.userUC.UpdateUser(ctx, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(user)
}

// DeleteUser godoc
// @Summary Delete a user
// @Description Delete a user by username
// @Tags users
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 204
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /users/{username} [delete]
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	username := c.Params("username")
	if username == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "username required"})
	}
	ctx := c.Context()
	err := h.userUC.DeleteUser(ctx, username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
