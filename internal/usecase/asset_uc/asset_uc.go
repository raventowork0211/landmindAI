package assetuc

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/logger"
	mediaassetsrepository "github.com/raventowork0211/landmindAI/internal/repository/media_assets_repository"
	propertiesrepository "github.com/raventowork0211/landmindAI/internal/repository/properties_repository"
	"go.uber.org/zap"
)

type assetUsecase struct {
	mediaAssetRepo mediaassetsrepository.MediaAssetRepo
	propertyRepo   propertiesrepository.PropertyRepo
	minioClient    *minio.Client
}

func NewAssetUsecase(mediaAssetRepo mediaassetsrepository.MediaAssetRepo, propertyRepo propertiesrepository.PropertyRepo, minioClient *minio.Client) AssetUsecase {
	return &assetUsecase{
		mediaAssetRepo: mediaAssetRepo,
		propertyRepo:   propertyRepo,
		minioClient:    minioClient,
	}
}

func (u *assetUsecase) UploadAsset(ctx context.Context, file *multipart.FileHeader, propertyID string) (*model.MediaAssetInput, error) {
	pid, err := uuid.Parse(propertyID)
	if err != nil {
		return nil, err
	}

	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	bucketName := "raven"
	objectName := fmt.Sprintf("%s/%s%s", propertyID, uuid.New().String(), filepath.Ext(file.Filename))
	contentType := file.Header.Get("Content-Type")

	_, err = u.minioClient.PutObject(ctx, bucketName, objectName, src, file.Size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return nil, err
	}

	asset := &model.MediaAssetInput{
		PropertyId:  pid,
		MinioBucket: bucketName,
		MinioPath:   objectName,
		MediaType:   contentType,
		IsProcessed: false,
	}

	created, err := u.mediaAssetRepo.CreateMediaAsset(ctx, asset)
	if err != nil {
		return nil, err
	}

	currentProperty, err := u.propertyRepo.GetProperty(ctx, propertyID)
	if err != nil {
		return nil, err
	}

	newProperty, err := u.propertyRepo.UpdateProperty(ctx, &model.PropertyInput{
		ID:        currentProperty.ID,
		UserID:    currentProperty.UserID,
		Status:    currentProperty.Status,
		Title:     currentProperty.Title,
		Address:   currentProperty.Address,
		District:  currentProperty.District,
		City:      currentProperty.City,
		Price:     currentProperty.Price,
		PriceUnit: currentProperty.PriceUnit,
		Type:      currentProperty.Type,
		Specs:     currentProperty.Specs,
		Features:  currentProperty.Features,
		Vibe:      currentProperty.Vibe,
		Media:     currentProperty.Media,
	})
	if err != nil {
		return nil, err
	}

	newProperty.Media = append(newProperty.Media, struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	}{
		Type: contentType,
		URL:  created.MinioPath,
	})

	logger.ZapLogger.Info("Updated new media asset into property", zap.Any("property ", newProperty))

	return created, nil
}
