package mediaasset

import (
	"github.com/gofiber/fiber/v2"
	_ "github.com/raventowork0211/landmindAI/internal/domain/model"
	assetuc "github.com/raventowork0211/landmindAI/internal/usecase/asset_uc"
)

type AssetHandler struct {
	assetUC assetuc.AssetUsecase
}

func NewAssetHandler(assetUC assetuc.AssetUsecase) AssetHandler {
	return AssetHandler{
		assetUC: assetUC,
	}
}

// PostAssets godoc
// @Summary Upload media asset
// @Description Upload a file to MinIO and create metadata
// @Tags assets
// @Security     BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param property_id formData string true "Property ID"
// @Param file formData file true "File to upload"
// @Success 201 {object} model.MediaAssetInput
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /assets [post]
func (h *AssetHandler) PostAssets(c *fiber.Ctx) error {
	propertyID := c.FormValue("property_id")
	if propertyID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "property_id required"})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "file required"})
	}

	ctx := c.Context()
	asset, err := h.assetUC.UploadAsset(ctx, file, propertyID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(asset)
}
