package mediaasset

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/minio/minio-go/v7"

	minio_client "github.com/raventowork0211/landmindAI/internal/infrastructure/minio"
)

// Register account godoc
// @Summary      Show an account
// @Description  get string by ID
// @Tags         accounts
// @Accept       multipart/form-data
// @Produce      json
// @Param        documents   formData file  true  "Account ID"
// @Router       /assets [post]
func (ah *AssetHandler) PostAssets(c *fiber.Ctx) error {
	ctx := context.Background()
	form, err := c.MultipartForm()
	if err != nil {
		return err
	}
	// => *multipart.Form

	// Get all files from "documents" key:
	files := form.File["documents"]
	// => []*multipart.FileHeader

	// Loop through files:
	for _, file := range files {
		fmt.Println(file.Filename, file.Size, file.Header["Content-Type"][0])

		buffer, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": true,
				"msg":   err.Error(),
			})
		}
		defer buffer.Close()
		// => "tutorial.pdf" 360641 "application/pdf"
		info, err := minio_client.Client.PutObject(ctx, "raven", fmt.Sprintf("house-assets/%s", file.Filename), buffer, file.Size, minio.PutObjectOptions{ContentType: file.Header["Content-Type"][0]})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": true,
				"msg":   err.Error(),
			})
		}
		fmt.Println("info", info)

	}
	return c.Status(fiber.StatusAccepted).JSON(
		fiber.Map{
			"msg": "put object done",
		})
}
