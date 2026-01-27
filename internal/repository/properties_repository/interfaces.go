package propertiesrepository

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type PropertyRepo interface {
	CreateProperty(ctx context.Context, property *model.PropertyInput) (*model.PropertyInput, error)
	GetProperty(ctx context.Context, id string) (*model.PropertyInput, error)
	ListProperties(ctx context.Context) ([]*model.PropertyInput, error)
	UpdateProperty(ctx context.Context, property *model.PropertyInput) (*model.PropertyInput, error)
	DeleteProperty(ctx context.Context, id string) error
}
