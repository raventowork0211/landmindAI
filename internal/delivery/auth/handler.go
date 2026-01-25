package auth

import authuc "github.com/raventowork0211/landmindAI/internal/usecase/auth_uc"

type AuthHandler struct {
	pwdUC     authuc.PasswordUC
	sessionUC authuc.SessionUC
}

func NewAuthHandler(pwdUC authuc.PasswordUC, sessionUC authuc.SessionUC) AuthHandler {
	return AuthHandler{
		pwdUC:     pwdUC,
		sessionUC: sessionUC,
	}
}
