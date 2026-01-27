package useruc

import (
	"context"
	"time"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/middleware"
	userrepository "github.com/raventowork0211/landmindAI/internal/repository/user_repository"
)

type userUC struct {
	userRepo userrepository.UserRepo
}

func NewUserUC(userRepo userrepository.UserRepo) UserUC {
	return &userUC{
		userRepo: userRepo,
	}
}

func (u *userUC) CreateUser(ctx context.Context, req model.CreateUserReq) (model.CreateUserResp, error) {
	hashPassword, err := middleware.HashPassword(req.Password)
	if err != nil {
		return model.CreateUserResp{}, err
	}

	newUser := &model.User{
		Fullname: req.Fullname,
		Username: req.Username,
		Password: hashPassword,
		Email:    req.Email,
		Role:     req.Role,
		Avatar:   req.Avatar,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
		Active:   true,
	}

	created, err := u.userRepo.CreateUser(ctx, newUser)
	if err != nil {
		return model.CreateUserResp{}, err
	}
	return model.CreateUserResp{User: *created}, nil
}

func (u *userUC) GetUser(ctx context.Context, req model.GetUserReq) (model.User, error) {
	user, err := u.userRepo.GetUser(ctx, req.Username)
	if err != nil {
		return model.User{}, err
	}
	return *user, nil
}

func (u *userUC) ListUsers(ctx context.Context, req model.ListUserReq) ([]model.User, error) {
	usersPtr, err := u.userRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	var users []model.User
	for _, ptr := range usersPtr {
		users = append(users, *ptr)
	}
	return users, nil
}

func (u *userUC) UpdateUser(ctx context.Context, req model.UpdateUserReq) (model.User, error) {
	existing, err := u.userRepo.GetUser(ctx, req.Username)
	if err != nil {
		return model.User{}, err
	}

	existing.Fullname = req.Fullname
	existing.Role = req.Role
	existing.Avatar = req.Avatar
	existing.Email = req.Email
	existing.Active = req.Active
	existing.UpdateAt = time.Now()

	err = u.userRepo.UpdateUser(ctx, existing)
	if err != nil {
		return model.User{}, err
	}
	return *existing, nil
}

func (u *userUC) DeleteUser(ctx context.Context, username string) error {
	return u.userRepo.DeleteUser(ctx, username)
}
