package propertyuc

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type PropertyUsecase interface {
	CreateProperty(ctx context.Context, input *model.PropertyInput) (*model.PropertyInput, error)
	GetProperty(ctx context.Context, id string) (*model.PropertyInput, error)
	ListProperties(ctx context.Context) ([]*model.PropertyInput, error)
	UpdateProperty(ctx context.Context, input *model.PropertyInput) (*model.PropertyInput, error)
	DeleteProperty(ctx context.Context, id string) error
}
