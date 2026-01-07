package minio_client

import (
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7"
)

type Minio struct {
	endpoint string
	accessKey string
	secretKey string
	useSSL bool
}

func NewMinio(endpoint , accessKey, secretKey string, useSSL bool) *Minio {
	return &Minio{
		endpoint: endpoint,
		accessKey: accessKey,
		secretKey: secretKey,
		useSSL: useSSL,
	}
}

func (m *Minio) InitMinioClient() (*minio.Client, error) {
	minioClient, err := minio.New(m.endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(m.accessKey, m.secretKey, ""),
		Secure: m.useSSL,
	})
	if err != nil {
		return nil, err
	}
	return minioClient, nil
}

