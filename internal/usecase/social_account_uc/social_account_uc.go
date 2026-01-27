package socialaccountuc

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
	socialaccountsrepository "github.com/raventowork0211/landmindAI/internal/repository/social_accounts_repository"
)

type socialAccountUsecase struct {
	repo socialaccountsrepository.SocialAccountRepo
}

func NewSocialAccountUsecase(repo socialaccountsrepository.SocialAccountRepo) SocialAccountUsecase {
	return &socialAccountUsecase{
		repo: repo,
	}
}

func (u *socialAccountUsecase) CreateSocialAccount(ctx context.Context, input *model.SocialAccount) (*model.SocialAccount, error) {
	return u.repo.CreateSocialAccount(ctx, input)
}

func (u *socialAccountUsecase) GetSocialAccount(ctx context.Context, id string) (*model.SocialAccount, error) {
	return u.repo.GetSocialAccount(ctx, id)
}

func (u *socialAccountUsecase) ListSocialAccounts(ctx context.Context) ([]*model.SocialAccount, error) {
	return u.repo.ListSocialAccounts(ctx)
}

func (u *socialAccountUsecase) UpdateSocialAccount(ctx context.Context, input *model.SocialAccount) (*model.SocialAccount, error) {
	return u.repo.UpdateSocialAccount(ctx, input)
}

func (u *socialAccountUsecase) DeleteSocialAccount(ctx context.Context, id string) error {
	return u.repo.DeleteSocialAccount(ctx, id)
}
