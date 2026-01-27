package propertyuc

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
	propertiesrepository "github.com/raventowork0211/landmindAI/internal/repository/properties_repository"
)

type propertyUsecase struct {
	propertyRepo propertiesrepository.PropertyRepo
}

func NewPropertyUsecase(propertyRepo propertiesrepository.PropertyRepo) PropertyUsecase {
	return &propertyUsecase{
		propertyRepo: propertyRepo,
	}
}

func (u *propertyUsecase) CreateProperty(ctx context.Context, input *model.PropertyInput) (*model.PropertyInput, error) {
	// Add business logic/validation here if needed
	return u.propertyRepo.CreateProperty(ctx, input)
}

func (u *propertyUsecase) GetProperty(ctx context.Context, id string) (*model.PropertyInput, error) {
	return u.propertyRepo.GetProperty(ctx, id)
}

func (u *propertyUsecase) ListProperties(ctx context.Context) ([]*model.PropertyInput, error) {
	return u.propertyRepo.ListProperties(ctx)
}

func (u *propertyUsecase) UpdateProperty(ctx context.Context, input *model.PropertyInput) (*model.PropertyInput, error) {
	// Add business logic/validation here if needed
	return u.propertyRepo.UpdateProperty(ctx, input)
}

func (u *propertyUsecase) DeleteProperty(ctx context.Context, id string) error {
	return u.propertyRepo.DeleteProperty(ctx, id)
}
