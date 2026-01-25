package minio_client

import (
	"sync"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var (
	Client *minio.Client
	once   = &sync.Once{}
)

type Minio struct {
	endpoint  string
	accessKey string
	secretKey string
	useSSL    bool
}

func NewMinio(endpoint, accessKey, secretKey string, useSSL bool) *Minio {
	return &Minio{
		endpoint:  endpoint,
		accessKey: accessKey,
		secretKey: secretKey,
		useSSL:    useSSL,
	}
}

func (m *Minio) InitMinioClient() (*minio.Client, error) {
	var err error

	once.Do(func() {
		Client, err = minio.New(m.endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(m.accessKey, m.secretKey, ""),
			Secure: m.useSSL,
		})
		if err != nil {
			return
		}
	})
	return Client, nil
}
