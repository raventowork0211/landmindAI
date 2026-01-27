package mediaassetsrepository

import (
	"context"

	"github.com/google/uuid"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type MediaAssetRepo interface {
	CreateMediaAsset(ctx context.Context, property *model.MediaAssetInput) (*model.MediaAssetInput, error)
	GetMediaAsset(ctx context.Context, id uuid.UUID) (*model.MediaAssetInput, error)
	ListProperties(ctx context.Context) ([]*model.MediaAssetInput, error)
	UpdateMediaAsset(ctx context.Context, property *model.MediaAssetInput) (*model.MediaAssetInput, error)
	DeleteMediaAsset(ctx context.Context, id uuid.UUID) error
}
