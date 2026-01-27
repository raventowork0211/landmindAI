package mediaassetsrepository

import (
	"context"

	"github.com/google/uuid"
	"github.com/raventowork0211/landmindAI/db/house_db"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type mediaAssetRepo struct {
	houseStore *house_db.Queries
}

func NewMediaAssetRepo(houseStore *house_db.Queries) MediaAssetRepo {
	return &mediaAssetRepo{
		houseStore: houseStore,
	}
}

func (m *mediaAssetRepo) CreateMediaAsset(ctx context.Context, property *model.MediaAssetInput) (*model.MediaAssetInput, error) {
	mediaAsset, err := m.houseStore.CreateMediaAsset(ctx, house_db.CreateMediaAssetParams{
		PropertyID:  property.PropertyId,
		MinioBucket: property.MinioBucket,
		MinioPath:   property.MinioPath,
		MediaType:   property.MediaType,
		IsProcessed: property.IsProcessed,
	})
	if err != nil {
		return nil, err
	}
	return &model.MediaAssetInput{
		PropertyId:  mediaAsset.PropertyID,
		MinioBucket: mediaAsset.MinioBucket,
		MinioPath:   mediaAsset.MinioPath,
		MediaType:   mediaAsset.MediaType,
		IsProcessed: mediaAsset.IsProcessed,
	}, nil
}

func (m *mediaAssetRepo) GetMediaAsset(ctx context.Context, id uuid.UUID) (*model.MediaAssetInput, error) {
	mediaAsset, err := m.houseStore.GetMediaAsset(ctx, id)
	if err != nil {
		return nil, err
	}
	return &model.MediaAssetInput{
		PropertyId:  mediaAsset.PropertyID,
		MinioBucket: mediaAsset.MinioBucket,
		MinioPath:   mediaAsset.MinioPath,
		MediaType:   mediaAsset.MediaType,
		IsProcessed: mediaAsset.IsProcessed,
	}, nil
}

func (m *mediaAssetRepo) ListProperties(ctx context.Context) ([]*model.MediaAssetInput, error) {
	var mediaAssets []*model.MediaAssetInput
	mediaAssetsRlt, err := m.houseStore.ListMediaAssets(ctx)
	if err != nil {
		return nil, err
	}

	for _, mediaAsset := range mediaAssetsRlt {
		mediaAssets = append(mediaAssets, &model.MediaAssetInput{
			PropertyId:  mediaAsset.PropertyID,
			MinioBucket: mediaAsset.MinioBucket,
			MinioPath:   mediaAsset.MinioPath,
			MediaType:   mediaAsset.MediaType,
			IsProcessed: mediaAsset.IsProcessed,
		})
	}
	return mediaAssets, nil
}

func (m *mediaAssetRepo) UpdateMediaAsset(ctx context.Context, mediaAsset *model.MediaAssetInput) (*model.MediaAssetInput, error) {
	err := m.houseStore.UpdateMediaAsset(ctx, house_db.UpdateMediaAssetParams{
		PropertyID:  mediaAsset.PropertyId,
		MinioBucket: mediaAsset.MinioBucket,
		MinioPath:   mediaAsset.MinioPath,
		MediaType:   mediaAsset.MediaType,
		IsProcessed: mediaAsset.IsProcessed,
	})
	if err != nil {
		return nil, err
	}
	return &model.MediaAssetInput{
		PropertyId:  mediaAsset.PropertyId,
		MinioBucket: mediaAsset.MinioBucket,
		MinioPath:   mediaAsset.MinioPath,
		MediaType:   mediaAsset.MediaType,
		IsProcessed: mediaAsset.IsProcessed,
	}, nil
}

func (m *mediaAssetRepo) DeleteMediaAsset(ctx context.Context, id uuid.UUID) error {
	err := m.houseStore.DeleteMediaAsset(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
