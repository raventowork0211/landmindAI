package userrepository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/raventowork0211/landmindAI/db/house_db"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type userRepo struct {
	houseStore *house_db.Queries
}

func NewUserRepo(store *house_db.Queries) UserRepo {
	return &userRepo{
		houseStore: store,
	}
}

func (ur *userRepo) CreateUser(ctx context.Context, user *model.User) (*model.User, error) {
	userRsp, err := ur.houseStore.CreateUser(ctx, house_db.CreateUserParams{
		Fullname:     user.Fullname,
		Username:     user.Username,
		Password:     user.Password,
		Email:        user.Email,
		Avatar:       user.Avatar,
		Role:         user.Role,
		OtpSecret:    user.OTPSecret,
		AccessToken:  user.AccessToken,
		RefreshToken: user.RefreshToken,
	})
	if err != nil {
		return nil, err
	}
	return &model.User{
		Id:       userRsp.ID.String(),
		Fullname: userRsp.Fullname,
		Username: userRsp.Username,
		Email:    userRsp.Email,
		Avatar:   userRsp.Avatar,
		Role:     userRsp.Role,
	}, nil
}

func (ur *userRepo) GetUser(ctx context.Context, username string) (*model.User, error) {
	userResp, err := ur.houseStore.GetUser(ctx, username)
	if err != nil {
		return nil, err
	}
	return &model.User{
		Id:          userResp.ID.String(),
		Fullname:    userResp.Fullname,
		Username:    userResp.Username,
		Password:    userResp.Password,
		Email:       userResp.Email,
		Avatar:      userResp.Avatar,
		Role:        userResp.Role,
		Active:      userResp.Active.Bool,
		AccessToken: userResp.AccessToken,
		CreateAt:    userResp.CreateAt.Time,
		UpdateAt:    userResp.UpdateAt.Time,
		LastLoginAt: userResp.LastLoginAt.Time,
	}, nil
}

func (ur *userRepo) GetAll(ctx context.Context) ([]*model.User, error) {
	usersResp, err := ur.houseStore.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	var users []*model.User
	for _, userResp := range usersResp {
		users = append(users, &model.User{
			Id:          userResp.ID.String(),
			Fullname:    userResp.Fullname,
			Username:    userResp.Username,
			Email:       userResp.Email,
			Avatar:      userResp.Avatar,
			Role:        userResp.Role,
			Active:      userResp.Active.Bool,
			AccessToken: userResp.AccessToken,
			CreateAt:    userResp.CreateAt.Time,
			UpdateAt:    userResp.UpdateAt.Time,
			LastLoginAt: userResp.LastLoginAt.Time,
		})
	}
	return users, nil
}

func (ur *userRepo) UpdateUser(ctx context.Context, user *model.User) error {
	err := ur.houseStore.UpdateUser(ctx, house_db.UpdateUserParams{
		Username: user.Username,
		Password: user.Password,
		Fullname: user.Fullname,
		Avatar:   user.Avatar,
		Role:     user.Role,
		Email:    user.Email,
		Active: pgtype.Bool{
			Bool:  user.Active,
			Valid: true,
		},
		AccessToken:  user.AccessToken,
		RefreshToken: user.RefreshToken,
		OtpSecret:    user.OTPSecret,
	})
	if err != nil {
		return err
	}
	return nil
}

func (ur *userRepo) DeleteUser(ctx context.Context, username string) error {
	err := ur.houseStore.DeleteUser(ctx, username)
	if err != nil {
		return err
	}
	return nil
}
