package delivery

import (
	"github.com/raventowork0211/landmindAI/internal/delivery/auth"
	mediaasset "github.com/raventowork0211/landmindAI/internal/delivery/media_asset"
	"github.com/raventowork0211/landmindAI/internal/delivery/post"
	"github.com/raventowork0211/landmindAI/internal/delivery/property"
	socialaccount "github.com/raventowork0211/landmindAI/internal/delivery/social_account"
	"github.com/raventowork0211/landmindAI/internal/delivery/user"
	assetuc "github.com/raventowork0211/landmindAI/internal/usecase/asset_uc"
	authuc "github.com/raventowork0211/landmindAI/internal/usecase/auth_uc"
	postuc "github.com/raventowork0211/landmindAI/internal/usecase/post_uc"
	propertyuc "github.com/raventowork0211/landmindAI/internal/usecase/property_uc"
	socialaccountuc "github.com/raventowork0211/landmindAI/internal/usecase/social_account_uc"
	useruc "github.com/raventowork0211/landmindAI/internal/usecase/user_uc"
)

type HttpHandler struct {
	Auth          auth.AuthHandler
	Asset         mediaasset.AssetHandler
	Property      property.PropertyHandler
	Post          post.PostHandler
	SocialAccount socialaccount.SocialAccountHandler
	User          user.UserHandler
}

func NewHttpHandler(
	pwdUC authuc.PasswordUC,
	sessionUC authuc.SessionUC,
	propertyUC propertyuc.PropertyUsecase,
	assetUC assetuc.AssetUsecase,
	postUC postuc.PostUsecase,
	socialAccountUC socialaccountuc.SocialAccountUsecase,
	userUC useruc.UserUC,
) *HttpHandler {
	return &HttpHandler{
		Auth:          auth.NewAuthHandler(pwdUC, sessionUC),
		Asset:         mediaasset.NewAssetHandler(assetUC),
		Property:      property.NewPropertyHandler(propertyUC),
		Post:          post.NewPostHandler(postUC),
		SocialAccount: socialaccount.NewSocialAccountHandler(socialAccountUC),
		User:          user.NewUserHandler(userUC),
	}
}
