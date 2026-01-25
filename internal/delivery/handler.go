package delivery

import (
	"github.com/raventowork0211/landmindAI/internal/delivery/auth"
	mediaasset "github.com/raventowork0211/landmindAI/internal/delivery/media_asset"
	authuc "github.com/raventowork0211/landmindAI/internal/usecase/auth_uc"
)

type HttpHandler struct {
	Auth  auth.AuthHandler
	Asset mediaasset.AssetHandler
}

func NewHttpHandler(pwdUC authuc.PasswordUC, sessionUC authuc.SessionUC) *HttpHandler {
	return &HttpHandler{
		Auth:  auth.NewAuthHandler(pwdUC, sessionUC),
		Asset: mediaasset.NewAssetHandler(),
	}
}
