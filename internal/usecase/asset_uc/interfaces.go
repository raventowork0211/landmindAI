package assetuc

import (
	"context"
	"mime/multipart"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type AssetUsecase interface {
	UploadAsset(ctx context.Context, file *multipart.FileHeader, propertyID string) (*model.MediaAssetInput, error)
}
