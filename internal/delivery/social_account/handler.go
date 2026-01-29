package socialaccount

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
	socialaccountuc "github.com/raventowork0211/landmindAI/internal/usecase/social_account_uc"
)

type SocialAccountHandler struct {
	socialAccountUC socialaccountuc.SocialAccountUsecase
}

func NewSocialAccountHandler(socialAccountUC socialaccountuc.SocialAccountUsecase) SocialAccountHandler {
	return SocialAccountHandler{
		socialAccountUC: socialAccountUC,
	}
}

// CreateSocialAccount godoc
// @Summary Create a social account
// @Description Create a new social account
// @Tags social-accounts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param account body model.SocialAccount true "Social Account Input"
// @Success 201 {object} model.SocialAccount
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /social-accounts [post]
func (h *SocialAccountHandler) CreateSocialAccount(c *fiber.Ctx) error {
	var input model.SocialAccount
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()
	created, err := h.socialAccountUC.CreateSocialAccount(ctx, &input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

// GetSocialAccount godoc
// @Summary Get a social account
// @Description Get a social account by ID
// @Tags social-accounts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Success 200 {object} model.SocialAccount
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /social-accounts/{id} [get]
func (h *SocialAccountHandler) GetSocialAccount(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id required"})
	}
	ctx := c.Context()
	p, err := h.socialAccountUC.GetSocialAccount(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(p)
}

// ListSocialAccounts godoc
// @Summary List social accounts
// @Description List all social accounts
// @Tags social-accounts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Success 200 {array} model.SocialAccount
// @Failure 500 {object} string
// @Router /social-accounts [get]
func (h *SocialAccountHandler) ListSocialAccounts(c *fiber.Ctx) error {
	ctx := c.Context()
	list, err := h.socialAccountUC.ListSocialAccounts(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(list)
}

// UpdateSocialAccount godoc
// @Summary Update a social account
// @Description Update a social account by ID
// @Tags social-accounts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Param account body model.SocialAccount true "Social Account Input"
// @Success 200 {object} model.SocialAccount
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /social-accounts/{id} [put]
func (h *SocialAccountHandler) UpdateSocialAccount(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id required"})
	}
	var input model.SocialAccount
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	input.Id = id

	ctx := c.Context()
	updated, err := h.socialAccountUC.UpdateSocialAccount(ctx, &input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(updated)
}

// DeleteSocialAccount godoc
// @Summary Delete a social account
// @Description Delete a social account by ID
// @Tags social-accounts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Account ID"
// @Success 204
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /social-accounts/{id} [delete]
func (h *SocialAccountHandler) DeleteSocialAccount(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id required"})
	}
	ctx := c.Context()
	err := h.socialAccountUC.DeleteSocialAccount(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
