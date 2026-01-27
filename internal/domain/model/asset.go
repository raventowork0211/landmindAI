package model

import "github.com/google/uuid"

type MediaAssetInput struct {
	PropertyId  uuid.UUID `json:"property_id"`
	MinioBucket string    `json:"minio_bucket"`
	MinioPath   string    `json:"minio_path"`
	MediaType   string    `json:"media_type"`
	IsProcessed bool      `json:"is_process"`
}
