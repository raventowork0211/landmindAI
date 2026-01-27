package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/casbin/casbin"
	"github.com/gofiber/contrib/fiberzap/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/minio/minio-go/v7"
	_ "github.com/raventowork0211/landmindAI/docs"
	"github.com/raventowork0211/landmindAI/internal/delivery"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/config"
	pgclient "github.com/raventowork0211/landmindAI/internal/infrastructure/db/pg_client"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/logger"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/middleware"
	minio_client "github.com/raventowork0211/landmindAI/internal/infrastructure/minio"
	mediaassetsrepository "github.com/raventowork0211/landmindAI/internal/repository/media_assets_repository"
	postsrepository "github.com/raventowork0211/landmindAI/internal/repository/posts_repository"
	propertiesrepository "github.com/raventowork0211/landmindAI/internal/repository/properties_repository"
	socialaccountsrepository "github.com/raventowork0211/landmindAI/internal/repository/social_accounts_repository"
	userrepository "github.com/raventowork0211/landmindAI/internal/repository/user_repository"
	assetuc "github.com/raventowork0211/landmindAI/internal/usecase/asset_uc"
	authuc "github.com/raventowork0211/landmindAI/internal/usecase/auth_uc"
	postuc "github.com/raventowork0211/landmindAI/internal/usecase/post_uc"
	propertyuc "github.com/raventowork0211/landmindAI/internal/usecase/property_uc"
	socialaccountuc "github.com/raventowork0211/landmindAI/internal/usecase/social_account_uc"
	useruc "github.com/raventowork0211/landmindAI/internal/usecase/user_uc"
	fiberSwagger "github.com/swaggo/fiber-swagger"
	"go.uber.org/zap"
)

func initPermissionLoader(cfg *config.Configuration) (*casbin.Enforcer, error) {
	enforcer := casbin.NewEnforcer(cfg.PermissionConfig.Model, cfg.PermissionConfig.Policy)
	err := enforcer.LoadPolicy()
	if err != nil {
		return nil, fmt.Errorf("cannot load policy: %v", err)
	}

	logger.ZapLogger.Info("Loaded policies", zap.Int("count", len(enforcer.GetPolicy())))
	enforcer.AddFunction("removePrefix", func(args ...interface{}) (interface{}, error) {
		obj := args[0].(string)
		prefix := args[1].(string)
		return removePrefix(obj, prefix), nil
	})
	return enforcer, nil
}

func removePrefix(obj string, prefix string) string {
	if strings.HasPrefix(obj, prefix) {
		return strings.TrimPrefix(obj, prefix)
	}
	return obj
}

// @title           Swagger Example API
// @version         1.0
// @description     This is a sample server celler server.
// @termsOfService  http://swagger.io/terms/
// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io
// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html
// @host      localhost:8080
// @BasePath  /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	configPath := flag.String("configFile", "", "config file path")
	flag.Parse()

	fmt.Println(*configPath)
	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(err)
	}

	zapLogger := logger.CreateLogger()
	defer zapLogger.Sync()

	store := pgclient.Get(cfg)

	// Repositories
	userRepo := userrepository.NewUserRepo(store)
	propertiesRepo := propertiesrepository.NewPropertyRepo(store)
	postsRepo := postsrepository.NewPostRepo(store)
	socialAccountRepo := socialaccountsrepository.NewSocialAccountRepo(store)
	mediaAssetRepo := mediaassetsrepository.NewMediaAssetRepo(store)

	minioImpl := minio_client.NewMinio(fmt.Sprintf("%s:%d", cfg.Server.MinioServer.Ip, cfg.Server.MinioServer.Port), cfg.Server.MinioServer.AccessKey, cfg.Server.MinioServer.SecretKey, false)
	minioClient, err := minioImpl.InitMinioClient()
	if err != nil {
		panic(err)
	}

	// UseCases
	pwdUC := authuc.NewPasswordUC(userRepo)
	sessionUC := authuc.NewSessionUC(userRepo)
	propertyUC := propertyuc.NewPropertyUsecase(propertiesRepo)
	postUC := postuc.NewPostUsecase(postsRepo)
	socialAccountUC := socialaccountuc.NewSocialAccountUsecase(socialAccountRepo)
	userUC := useruc.NewUserUC(userRepo)
	assetUC := assetuc.NewAssetUsecase(mediaAssetRepo, minioClient)

	// Handler
	httpHandler := delivery.NewHttpHandler(
		pwdUC,
		sessionUC,
		propertyUC,
		assetUC,
		postUC,
		socialAccountUC,
		userUC,
	)

	enforcer, err := initPermissionLoader(cfg)
	if err != nil {
		logger.ZapLogger.Error("initPermissionLoader: ", zap.Error(err))
	}

	err = minioClient.MakeBucket(context.Background(), "raven", minio.MakeBucketOptions{})
	if err != nil {
		fmt.Println("Bucket is already exists")
	}

	RegisterRoutes(cfg, zapLogger, enforcer, httpHandler)
}

func RegisterRoutes(cfg *config.Configuration, zapLogger *zap.Logger, enforcer *casbin.Enforcer, httpHandler *delivery.HttpHandler) {
	app := fiber.New()

	app.Use(fiberzap.New(fiberzap.Config{
		Logger: zapLogger,
	}))

	v1 := app.Group("/api/v1")

	auth := v1.Group("/auth")
	{
		auth.Post("/register", httpHandler.Auth.Register)
		auth.Post("/login", httpHandler.Auth.Login)
		auth.Post("/renew-token", httpHandler.Auth.RenewToken)
		auth.Post("/reset-password", httpHandler.Auth.ResetPwd)
		auth.Post("/logout", httpHandler.Auth.Logout)
	}

	// Pubic Property Routes
	properties := v1.Group("/properties")
	{
		properties.Get("/", httpHandler.Property.ListProperties)
		properties.Get("/:id", httpHandler.Property.GetProperty)
	}

	protected := v1.Group("/", middleware.AuthMiddleware(enforcer))
	{
		// Auth Actions
		protected.Post("/auth/change-password", httpHandler.Auth.ChangePwd)

		// Asset Management
		protected.Post("/assets", httpHandler.Asset.PostAssets)

		// Property Management (Protected)
		protected.Post("/properties", httpHandler.Property.CreateProperty)
		protected.Put("/properties/:id", httpHandler.Property.UpdateProperty)
		protected.Delete("/properties/:id", httpHandler.Property.DeleteProperty)

		// Post Management
		protected.Post("/posts", httpHandler.Post.CreatePost)
		protected.Get("/posts", httpHandler.Post.ListPosts)
		protected.Get("/posts/:id", httpHandler.Post.GetPost)
		protected.Put("/posts/:id", httpHandler.Post.UpdatePost)
		protected.Delete("/posts/:id", httpHandler.Post.DeletePost)

		// Social Account Management
		protected.Post("/social-accounts", httpHandler.SocialAccount.CreateSocialAccount)
		protected.Get("/social-accounts", httpHandler.SocialAccount.ListSocialAccounts)
		protected.Get("/social-accounts/:id", httpHandler.SocialAccount.GetSocialAccount)
		protected.Put("/social-accounts/:id", httpHandler.SocialAccount.UpdateSocialAccount)
		protected.Delete("/social-accounts/:id", httpHandler.SocialAccount.DeleteSocialAccount)

		// User Management
		protected.Post("/users", httpHandler.User.CreateUser)
		protected.Get("/users", httpHandler.User.ListUsers)
		protected.Get("/users/:username", httpHandler.User.GetUser) // Using username as ID
		protected.Put("/users/:username", httpHandler.User.UpdateUser)
		protected.Delete("/users/:username", httpHandler.User.DeleteUser)
	}

	app.Get("/swagger/*", fiberSwagger.WrapHandler)
	log.Fatal(app.Listen(fmt.Sprintf(":%d", cfg.Server.HttpServer.Port)))
}
