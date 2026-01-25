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
	userrepository "github.com/raventowork0211/landmindAI/internal/repository/user_repository"
	authuc "github.com/raventowork0211/landmindAI/internal/usecase/auth_uc"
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
	userRepo := userrepository.NewUserRepo(store)

	pwdUC := authuc.NewPasswordUC(userRepo)
	sessionUC := authuc.NewSessionUC(userRepo)
	httpHandler := delivery.NewHttpHandler(pwdUC, sessionUC)
	minioImpl := minio_client.NewMinio(fmt.Sprintf("%s:%d", cfg.Server.MinioServer.Ip, cfg.Server.MinioServer.Port), cfg.Server.MinioServer.AccessKey, cfg.Server.MinioServer.SecretKey, false)

	minioClient, err := minioImpl.InitMinioClient()
	if err != nil {
		panic(err)
	}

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

	protected := v1.Group("/", middleware.AuthMiddleware(enforcer))
	{
		// Auth Actions
		protected.Post("/auth/change-password", httpHandler.Auth.ChangePwd)

		// Asset Management
		protected.Post("/assets", httpHandler.Asset.PostAssets)
	}

	app.Get("/swagger/*", fiberSwagger.WrapHandler)
	log.Fatal(app.Listen(fmt.Sprintf(":%d", cfg.Server.HttpServer.Port)))
}
