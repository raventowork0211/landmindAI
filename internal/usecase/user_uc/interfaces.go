package useruc

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type UserUC interface {
	CreateUser(ctx context.Context, req model.CreateUserReq) (model.CreateUserResp, error)
	GetUser(ctx context.Context, req model.GetUserReq) (model.User, error)
	ListUsers(ctx context.Context, req model.ListUserReq) ([]model.User, error)
	UpdateUser(ctx context.Context, req model.UpdateUserReq) (model.User, error)
	DeleteUser(ctx context.Context, username string) error
}
