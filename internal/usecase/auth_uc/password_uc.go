package authuc

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/pquerna/otp"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/middleware"
	userrepository "github.com/raventowork0211/landmindAI/internal/repository/user_repository"
)

type passwordUC struct {
	mu             sync.Mutex
	userRepo       userrepository.UserRepo
	UserInterfaces map[string]*model.UserAttrs
}

func NewPasswordUC(userRepo userrepository.UserRepo) PasswordUC {
	return &passwordUC{
		userRepo: userRepo,
	}
}

func (pu *passwordUC) ResetPassword(ctx context.Context, req *model.ResetPwdReq) (*model.ResetPwdResp, error) {
	user, err := pu.userRepo.GetUser(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	otpKey, err := otp.NewKeyFromURL(user.OTPSecret)
	if err != nil {
		return nil, err
	}
	if !middleware.VerifyTOTP(req.OTP, otpKey.Secret()) {
		return nil, fmt.Errorf("OTP is expired or invalid")
	}

	hashPassword, err := middleware.HashPassword(req.NewPassword)
	if err != nil {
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
	if err := pu.userRepo.UpdateUser(ctx, &model.User{
		Username:     user.Username,
		Fullname:     user.Fullname,
		Email:        user.Email,
		Avatar:       user.Avatar,
		Password:     hashPassword,
		Role:         user.Role,
		Active:       user.Active,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		OTPSecret:    user.OTPSecret,
	}); err != nil {
		return nil, err
	}
	return &model.ResetPwdResp{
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
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (pu *passwordUC) GenerateOtpImage(ctx context.Context, req *model.GenerateOTPReq) (*model.GenerateOTPResp, error) {
	user, err := pu.userRepo.GetUser(ctx, req.Username)
	if err != nil {
		return nil, err
	}

	// Generate new OTP Secret and QR Code
	otpKey, imgStr, err := middleware.GenerateTOPT("SKYWALL", req.Username)
	if err != nil {
		return nil, fmt.Errorf("could not generate otp")
	}

	if err := pu.userRepo.UpdateUser(ctx, &model.User{
		Username:     user.Username,
		Fullname:     user.Fullname,
		Email:        user.Email,
		Avatar:       user.Avatar,
		Password:     user.Password,
		Role:         user.Role,
		Active:       user.Active,
		AccessToken:  user.AccessToken,
		RefreshToken: user.RefreshToken,
		OTPSecret:    otpKey,
	}); err != nil {
		return nil, err
	}

	return &model.GenerateOTPResp{
		OTPImage:  imgStr,
		SecretKey: otpKey,
	}, nil
}

func (pu *passwordUC) ChangePassword(ctx context.Context, req *model.ChangePwdReq) error {
	if req.Password == req.NewPassword {
		return fmt.Errorf("new password is same as password, please retry")
	}

	user, err := pu.userRepo.GetUser(ctx, req.Username)
	if err != nil {
		return err
	}
	if !middleware.CheckPasswordHash(req.Password, user.Password) {
		return fmt.Errorf("invalid password")
	}

	hashPassword, err := middleware.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("invalid password")
	}

	refreshToken, err := middleware.GenerateJWT(user, time.Hour*24*30)
	if err != nil {
		return fmt.Errorf("could not generate refresh token")
	}

	if err := pu.userRepo.UpdateUser(ctx, &model.User{
		Username:     user.Username,
		Fullname:     user.Fullname,
		Email:        user.Email,
		Avatar:       user.Avatar,
		Password:     hashPassword,
		Role:         user.Role,
		Active:       user.Active,
		AccessToken:  user.AccessToken,
		RefreshToken: refreshToken,
		OTPSecret:    user.OTPSecret,
	}); err != nil {
		return err
	}
	return nil
}

func (pu *passwordUC) RegenerateOTP(ctx context.Context, req *model.RegenerateOTPReq) (*model.RegenerateOTPResp, error) {
	user, err := pu.userRepo.GetUser(ctx, req.Username)
	if err != nil {
		return nil, err
	}

	// check same otp key
	otpKey, err := otp.NewKeyFromURL(user.OTPSecret)
	if err != nil {
		return nil, err
	}
	if !middleware.VerifyTOTP(req.OTP, otpKey.Secret()) {
		return nil, fmt.Errorf("OTP is expired or invalid")
	}

	newOtpKey, _, err := middleware.GenerateTOPTWithPeriod("SKYWALL", req.Username)
	if err != nil {
		return nil, fmt.Errorf("could not generate otp")
	}

	pu.mu.Lock()
	pu.UserInterfaces[req.Username] = &model.UserAttrs{
		SecretKey:   newOtpKey,
		CurrentTime: time.Now(),
	}
	pu.mu.Unlock()

	return &model.RegenerateOTPResp{
		SecretKey: newOtpKey,
	}, nil
}
