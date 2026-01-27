package authuc

import (
	"context"
	"fmt"
	"time"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/middleware"
	userrepository "github.com/raventowork0211/landmindAI/internal/repository/user_repository"
)

type sessionUC struct {
	userRepo userrepository.UserRepo
}

func NewSessionUC(userRepo userrepository.UserRepo) SessionUC {
	return &sessionUC{
		userRepo: userRepo,
	}
}

func (su *sessionUC) Register(ctx context.Context, req *model.RegisterReq) (*model.RegisterResp, error) {
	hashPassword, err := middleware.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("invalid password")
	}

	currentUser, _ := su.userRepo.GetUser(ctx, req.Username)
	if currentUser != nil {
		return nil, fmt.Errorf("user %s is already exists", currentUser.Username)
	}
	otpKey, imgStr, err := middleware.GenerateTOPT("SKYWALL", req.Username)
	if err != nil {
		return nil, fmt.Errorf("could not generate otp")
	}

	user := &model.User{
		Id:        "",
		Fullname:  req.Fullname,
		Username:  req.Username,
		Password:  hashPassword,
		Email:     req.Email,
		Role:      req.Role,
		Avatar:    req.Avatar,
		OTPSecret: otpKey,
		CreateAt:  time.Now().UTC(),
		UpdateAt:  time.Now().UTC(),
	}

	accessToken, err := middleware.GenerateJWT(user, time.Hour*24*7)
	if err != nil {
		return nil, fmt.Errorf("could not generate access token")
	}
	refreshToken, err := middleware.GenerateJWT(user, time.Hour*24*30)
	if err != nil {
		return nil, fmt.Errorf("could not generate refresh token")
	}
	user.RefreshToken = refreshToken
	if _, err := su.userRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return &model.RegisterResp{
		User: model.User{
			Id:       user.Id,
			Fullname: user.Fullname,
			Username: user.Username,
			Email:    user.Email,
			Role:     user.Role,
			CreateAt: user.CreateAt.UTC(),
			UpdateAt: user.UpdateAt.UTC(),
		},
		OTPImage:     imgStr,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (su *sessionUC) Login(ctx context.Context, req *model.LoginReq) (*model.LoginResp, error) {
	user, err := su.userRepo.GetUser(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	fmt.Println(req.Password, user.Password)
	if !middleware.CheckPasswordHash(req.Password, user.Password) {
		return nil, fmt.Errorf("invalid password")
	}

	accessToken, err := middleware.GenerateJWT(user, time.Hour*24*7)
	if err != nil {
		return nil, fmt.Errorf("could not generate access token")
	}

	refreshToken, err := middleware.GenerateJWT(user, time.Hour*24*30)
	if err != nil {
		return nil, fmt.Errorf("could not generate refresh token")
	}

	if err := su.userRepo.UpdateUser(ctx, &model.User{
		Username:     user.Username,
		Fullname:     user.Fullname,
		Email:        user.Email,
		Avatar:       user.Avatar,
		Password:     user.Password,
		Role:         user.Role,
		Active:       true,
		AccessToken:  user.AccessToken,
		RefreshToken: refreshToken,
		OTPSecret:    user.OTPSecret,
		CreateAt:     user.CreateAt,
		UpdateAt:     user.UpdateAt,
		LastLoginAt:  time.Now(),
	}); err != nil {
		return nil, err
	}

	createAtTime := user.CreateAt.UTC()
	updateAtTime := user.UpdateAt.UTC()
	lastLoginAtTime := user.LastLoginAt.UTC()

	resp := &model.LoginResp{
		User: model.User{
			Id:          user.Id,
			Fullname:    user.Fullname,
			Username:    user.Username,
			Email:       user.Email,
			Role:        user.Role,
			CreateAt:    createAtTime,
			UpdateAt:    updateAtTime,
			LastLoginAt: lastLoginAtTime,
			Active:      user.Active,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return resp, nil
}

func (su *sessionUC) Logout(ctx context.Context, req *model.LogoutReq) (*model.LogoutResp, error) {
	claim, err := middleware.ParseJWT(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token")
	}

	expirationTime, err := claim.GetExpirationTime()
	if err != nil {
		return nil, fmt.Errorf("invalid token expire time")
	}
	if time.Now().UTC().After(expirationTime.UTC()) {
		return nil, fmt.Errorf("token expired")
	}

	user, err := su.userRepo.GetUser(ctx, claim.Username)
	if err != nil {
		return nil, err
	}

	if user.RefreshToken != req.RefreshToken {
		return nil, fmt.Errorf("wrong refresh token")
	}

	if err := su.userRepo.UpdateUser(ctx, &model.User{
		Username:     user.Username,
		Fullname:     user.Fullname,
		Email:        user.Email,
		Avatar:       user.Avatar,
		Password:     user.Password,
		Role:         user.Role,
		Active:       false,
		AccessToken:  user.AccessToken,
		RefreshToken: "",
		OTPSecret:    user.OTPSecret,
		CreateAt:     user.CreateAt,
		UpdateAt:     user.UpdateAt,
		LastLoginAt:  time.Now(),
	}); err != nil {
		return nil, err
	}

	return &model.LogoutResp{
		Username: claim.Username,
	}, nil
}

func (su *sessionUC) CheckSession(ctx context.Context, req *model.CheckSessionReq) (*model.CheckSessionResp, error) {
	claim, err := middleware.ParseJWT(req.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("invalid access token")
	}

	expirationTime, err := claim.GetExpirationTime()
	if err != nil {
		return nil, fmt.Errorf("invalid token expire time")
	}
	if time.Now().UTC().After(expirationTime.UTC()) {
		return nil, fmt.Errorf("token expired")
	}

	user, err := su.userRepo.GetUser(ctx, claim.Username)
	if err != nil {
		return nil, err
	}

	return &model.CheckSessionResp{
		User: model.User{
			Id:          user.Id,
			Fullname:    user.Fullname,
			Username:    user.Username,
			Email:       user.Email,
			Role:        user.Role,
			Avatar:      user.Avatar,
			CreateAt:    user.CreateAt.UTC(),
			UpdateAt:    user.UpdateAt.UTC(),
			LastLoginAt: user.LastLoginAt.UTC(),
			Active:      user.Active,
		},
	}, nil
}

func (su *sessionUC) RenewAccessToken(ctx context.Context, req *model.RenewAccessTokenReq) (*model.RenewAccessTokenResp, error) {
	claim, err := middleware.ParseJWT(req.RefreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid access token")
	}

	expirationTime, err := claim.GetExpirationTime()
	if err != nil {
		return nil, fmt.Errorf("invalid token expire time")
	}
	if time.Now().UTC().After(expirationTime.UTC()) {
		return nil, fmt.Errorf("token expired")
	}
	user, err := su.userRepo.GetUser(ctx, claim.Username)
	if err != nil {
		return nil, err
	}

	if user.RefreshToken != req.RefreshToken {
		return nil, fmt.Errorf("refresh token wrong")
	}

	accessToken, err := middleware.GenerateJWT(user, time.Hour*24*7)
	if err != nil {
		return nil, fmt.Errorf("could not generate access token")
	}

	return &model.RenewAccessTokenResp{
		AccessToken: accessToken,
		User: model.User{
			Id:          user.Id,
			Fullname:    user.Fullname,
			Username:    user.Username,
			Email:       user.Email,
			Role:        user.Role,
			CreateAt:    user.CreateAt.UTC(),
			UpdateAt:    user.UpdateAt.UTC(),
			LastLoginAt: user.LastLoginAt.UTC(),
			Active:      user.Active,
		},
	}, nil
}
