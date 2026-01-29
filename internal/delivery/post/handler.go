package post

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
	postuc "github.com/raventowork0211/landmindAI/internal/usecase/post_uc"
)

type PostHandler struct {
	postUC postuc.PostUsecase
}

func NewPostHandler(postUC postuc.PostUsecase) PostHandler {
	return PostHandler{
		postUC: postUC,
	}
}

// CreatePost godoc
// @Summary Create a new post
// @Description Create a new post with the input payload
// @Tags posts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param post body model.PostOutput true "Post Input"
// @Success 201 {object} model.PostOutput
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /posts [post]
func (h *PostHandler) CreatePost(c *fiber.Ctx) error {
	var input model.PostOutput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()
	created, err := h.postUC.CreatePost(ctx, &input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

// GetPost godoc
// @Summary Get a post by ID
// @Description Get a post by its ID
// @Tags posts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Post ID"
// @Success 200 {object} model.PostOutput
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /posts/{id} [get]
func (h *PostHandler) GetPost(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id required"})
	}
	ctx := c.Context()
	p, err := h.postUC.GetPost(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(p)
}

// ListPosts godoc
// @Summary List all posts
// @Description List all posts
// @Tags posts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Success 200 {array} model.PostOutput
// @Failure 500 {object} string
// @Router /posts [get]
func (h *PostHandler) ListPosts(c *fiber.Ctx) error {
	ctx := c.Context()
	list, err := h.postUC.ListPosts(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(list)
}

// UpdatePost godoc
// @Summary Update a post
// @Description Update a post by ID
// @Tags posts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Post ID"
// @Param post body model.PostOutput true "Post Input"
// @Success 200 {object} model.PostOutput
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /posts/{id} [put]
func (h *PostHandler) UpdatePost(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id required"})
	}
	var input model.PostOutput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	input.Id = id

	ctx := c.Context()
	updated, err := h.postUC.UpdatePost(ctx, &input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(updated)
}

// DeletePost godoc
// @Summary Delete a post
// @Description Delete a post by ID
// @Tags posts
// @Security     BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Post ID"
// @Success 204
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /posts/{id} [delete]
func (h *PostHandler) DeletePost(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id required"})
	}
	ctx := c.Context()
	err := h.postUC.DeletePost(ctx, id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
