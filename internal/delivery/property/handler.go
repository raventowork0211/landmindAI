package property

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
	propertyuc "github.com/raventowork0211/landmindAI/internal/usecase/property_uc"
)

type PropertyHandler struct {
	propertyUC propertyuc.PropertyUsecase
}

func NewPropertyHandler(propertyUC propertyuc.PropertyUsecase) PropertyHandler {
	return PropertyHandler{
		propertyUC: propertyUC,
	}
}

// CreateProperty godoc
// @Summary Create a new property
// @Description Create a new property with the input payload
// @Tags property
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param property body model.PropertyInput true "Property Input"
// @Success 201 {object} model.PropertyInput
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /properties [post]
func (h *PropertyHandler) CreateProperty(c *fiber.Ctx) error {
	var input model.PropertyInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	// Assuming Auth middleware sets UserID in locals if needed, or it's passed in body.
	// For now, trusting body or logic in usecase.

	ctx := c.Context()
	created, err := h.propertyUC.CreateProperty(ctx, &input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

// GetProperty godoc
// @Summary Get a property by ID
// @Description Get a property by its ID
// @Tags property
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Success 200 {object} model.PropertyInput
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /properties/{id} [get]
func (h *PropertyHandler) GetProperty(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id is required"})
	}

	ctx := c.Context()
	prop, err := h.propertyUC.GetProperty(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(prop)
}

// ListProperties godoc
// @Summary List all properties
// @Description List all properties
// @Tags property
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Success 200 {array} model.PropertyInput
// @Failure 500 {object} string
// @Router /properties [get]
func (h *PropertyHandler) ListProperties(c *fiber.Ctx) error {
	ctx := c.Context()
	props, err := h.propertyUC.ListProperties(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(props)
}

// UpdateProperty godoc
// @Summary Update a property
// @Description Update a property by ID
// @Tags property
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Param property body model.PropertyInput true "Property Input"
// @Success 200 {object} model.PropertyInput
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /properties/{id} [put]
func (h *PropertyHandler) UpdateProperty(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id is required"})
	}

	var input model.PropertyInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	input.ID = id // Ensure ID from param matches input

	ctx := c.Context()
	updated, err := h.propertyUC.UpdateProperty(ctx, &input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(updated)
}

// DeleteProperty godoc
// @Summary Delete a property
// @Description Delete a property by ID
// @Tags property
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Success 204
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /properties/{id} [delete]
func (h *PropertyHandler) DeleteProperty(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id is required"})
	}

	ctx := c.Context()
	err := h.propertyUC.DeleteProperty(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
