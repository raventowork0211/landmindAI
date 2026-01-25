package model

import "time"

type User struct {
	Id           int       `json:"id,omitempty"`
	Fullname     string    `json:"fullname,omitempty"`
	Username     string    `json:"username,omitempty"`
	Password     string    `json:"password_hash,omitempty"`
	Email        string    `json:"email,omitempty"`
	Role         string    `json:"role,omitempty"`
	Avatar       string    `json:"avatar,omitempty"`
	OTPSecret    string    `json:"otp_secret,omitempty"`
	AccessToken  string    `json:"access_token,omitempty"`
	RefreshToken string    `json:"refresh_token,omitempty"`
	CreateAt     time.Time `json:"create_at"`
	UpdateAt     time.Time `json:"update_at"`
	LastLoginAt  time.Time `json:"last_login_at"`
	Active       bool      `json:"active"`
}

type RegisterReq struct {
	Fullname string `json:"fullname" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password"`
	Avatar   string `json:"avatar"`
	Email    string `json:"email"`
	Role     string `json:"role" binding:"required"`
}

type RegisterResp struct {
	User         User   `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	OTPImage     string `json:"otp_image"`
}

type LoginReq struct {
	Username string
	Password string
}

type LoginResp struct {
	User         User   `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type CheckSessionReq struct {
	AccessToken string `json:"access_token"`
}

type CheckSessionResp struct {
	User User
}

type ResetPwdReq struct {
	Username    string `json:"username"`
	NewPassword string `json:"new_password"`
	OTP         string `json:"otp"`
}

type ResetPwdResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}

type ChangePwdReq struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	NewPassword string `json:"new_password"`
}

type ChangePwdResp struct{}

type RenewAccessTokenReq struct {
	RefreshToken string `json:"refresh_token"`
}

type RenewAccessTokenResp struct {
	AccessToken string `json:"access_token"`
	User        User   `json:"user"`
}

type GenerateOTPReq struct {
	Username string `json:"username"`
}

type GenerateOTPResp struct {
	OTPImage  string `json:"otp_image"`
	SecretKey string `json:"secret_key"`
}

type RegenerateOTPReq struct {
	Username string `json:"username"`
	OTP      string `json:"otp"`
}

type RegenerateOTPResp struct {
	SecretKey string `json:"secret_key"`
}

type UserAttrs struct {
	Name        string
	SecretKey   string
	Role        string
	CurrentTime time.Time
}

type LogoutReq struct {
	RefreshToken string `json:"refresh_token"`
}
type LogoutResp struct {
	Username string `json:"username"`
}
