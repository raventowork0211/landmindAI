package socialaccountuc

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type SocialAccountUsecase interface {
	CreateSocialAccount(ctx context.Context, input *model.SocialAccount) (*model.SocialAccount, error)
	GetSocialAccount(ctx context.Context, id string) (*model.SocialAccount, error)
	ListSocialAccounts(ctx context.Context) ([]*model.SocialAccount, error)
	UpdateSocialAccount(ctx context.Context, input *model.SocialAccount) (*model.SocialAccount, error)
	DeleteSocialAccount(ctx context.Context, id string) error
}
