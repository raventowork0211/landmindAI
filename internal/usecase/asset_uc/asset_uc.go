package assetuc

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
	mediaassetsrepository "github.com/raventowork0211/landmindAI/internal/repository/media_assets_repository"
)

type assetUsecase struct {
	repo        mediaassetsrepository.MediaAssetRepo
	minioClient *minio.Client
}

func NewAssetUsecase(repo mediaassetsrepository.MediaAssetRepo, minioClient *minio.Client) AssetUsecase {
	return &assetUsecase{
		repo:        repo,
		minioClient: minioClient,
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

	created, err := u.repo.CreateMediaAsset(ctx, asset)
	if err != nil {
		return nil, err
	}

	return created, nil
}
