package authuc

import (
	"context"

	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type PasswordUC interface {
	ResetPassword(ctx context.Context, req *model.ResetPwdReq) (*model.ResetPwdResp, error)
	GenerateOtpImage(ctx context.Context, req *model.GenerateOTPReq) (*model.GenerateOTPResp, error)
	ChangePassword(ctx context.Context, req *model.ChangePwdReq) error
	RegenerateOTP(ctx context.Context, req *model.RegenerateOTPReq) (*model.RegenerateOTPResp, error)
}

type SessionUC interface {
	Register(ctx context.Context, req *model.RegisterReq) (*model.RegisterResp, error)
	Login(ctx context.Context, req *model.LoginReq) (*model.LoginResp, error)
	Logout(ctx context.Context, req *model.LogoutReq) (*model.LogoutResp, error)
	CheckSession(ctx context.Context, req *model.CheckSessionReq) (*model.CheckSessionResp, error)
	RenewAccessToken(ctx context.Context, req *model.RenewAccessTokenReq) (*model.RenewAccessTokenResp, error)
}
