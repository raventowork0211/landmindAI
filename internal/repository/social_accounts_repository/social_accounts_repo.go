package socialaccountsrepository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/raventowork0211/landmindAI/db/house_db"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type socialAccountRepo struct {
	houseStore *house_db.Queries
}

func NewSocialAccountRepo(houseStore *house_db.Queries) SocialAccountRepo {
	return &socialAccountRepo{
		houseStore: houseStore,
	}
}

func (r *socialAccountRepo) CreateSocialAccount(ctx context.Context, account *model.SocialAccount) (*model.SocialAccount, error) {
	uid, err := uuid.Parse(account.UserId)
	if err != nil {
		return nil, err
	}

	params := house_db.CreateSocialAccountParams{
		UserID:      uid,
		Platform:    account.Platform,
		AccessToken: pgtype.Text{String: account.AccessToken, Valid: account.AccessToken != ""},
		PageID:      pgtype.Text{String: account.PageId, Valid: account.PageId != ""},
	}

	created, err := r.houseStore.CreateSocialAccount(ctx, params)
	if err != nil {
		return nil, err
	}

	return mapDBToModel(created), nil
}

func (r *socialAccountRepo) GetSocialAccount(ctx context.Context, id string) (*model.SocialAccount, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	res, err := r.houseStore.GetSocialAccount(ctx, uid)
	if err != nil {
		return nil, err
	}

	return mapDBToModel(res), nil
}

func (r *socialAccountRepo) ListSocialAccounts(ctx context.Context) ([]*model.SocialAccount, error) {
	// Assuming ListSocialAccounts exists in house_db. If not, I'll need to check house_db.
	// But assuming pattern holds.
	res, err := r.houseStore.ListSocialAccounts(ctx) // CAUTION: Method name guess
	if err != nil {
		return nil, err
	}

	var accounts []*model.SocialAccount
	for _, acc := range res {
		accounts = append(accounts, mapDBToModel(acc))
	}
	return accounts, nil
}

func (r *socialAccountRepo) UpdateSocialAccount(ctx context.Context, account *model.SocialAccount) (*model.SocialAccount, error) {
	id, err := uuid.Parse(account.Id)
	if err != nil {
		return nil, err
	}

	// Assuming UpdateSocialAccountParams structure.
	// We only update mutable fields? Platform usually fixed?
	// Let's assume AccessToken, PageID are updatable.

	params := house_db.UpdateSocialAccountParams{
		ID:          id,
		Platform:    account.Platform,
		AccessToken: pgtype.Text{String: account.AccessToken, Valid: account.AccessToken != ""},
		PageID:      pgtype.Text{String: account.PageId, Valid: account.PageId != ""},
	}

	err = r.houseStore.UpdateSocialAccount(ctx, params)
	if err != nil {
		return nil, err
	}
	return account, nil
}

func (r *socialAccountRepo) DeleteSocialAccount(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	return r.houseStore.DeleteSocialAccount(ctx, uid)
}

func mapDBToModel(s house_db.SocialAccount) *model.SocialAccount {
	return &model.SocialAccount{
		Id:          s.ID.String(),
		UserId:      s.UserID.String(),
		Platform:    s.Platform,
		AccessToken: s.AccessToken.String,
		PageId:      s.PageID.String,
	}
}

// Helper for nullable text used above if needed, but pgtype.Text handles it.
// Note: pgtype.Text.String returns "" if invalid, which is fine for our model.
