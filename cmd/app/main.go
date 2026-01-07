package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/minio/minio-go/v7"
	"github.com/raventowork0211/landmindAI/internal/delivery"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/config"
	minio_client "github.com/raventowork0211/landmindAI/internal/infrastructure/minio"
)

func main() {
	configPath := flag.String("configFile", "", "config file path")
	flag.Parse()
	
	fmt.Println(*configPath)
	cfg, err := config.Load(*configPath)
	if err != nil {
		panic(err)
	}
	
	httpHandler := delivery.NewHttpHandler()
	minioImpl := minio_client.NewMinio(fmt.Sprintf("%s:%d", cfg.Server.MinioServer.Ip, cfg.Server.MinioServer.Port), cfg.Server.MinioServer.AccessKey, cfg.Server.MinioServer.SecretKey, false)

	minioClient, err := minioImpl.InitMinioClient()
	if err != nil {
		panic(err)
	}

	err = minioClient.MakeBucket(context.Background(), "raven", minio.MakeBucketOptions{})
	
	if err != nil {
		panic(err)
	}

	RegisterRoutes(cfg, httpHandler)
}

func RegisterRoutes(cfg *config.Configuration, httpHandler *delivery.HttpHandler) {
	app := fiber.New()
	

    // GET /api/register
    app.Get("/api/*", httpHandler.Register)

    // GET /flights/LAX-SFO
    app.Get("/flights/:from-:to", httpHandler.GetFlight)

    // GET /dictionary.txt
    app.Get("/:file.:ext", httpHandler.GetDictionary)

    // GET /john
    app.Get("/:name", httpHandler.GetName) 

	log.Fatal(app.Listen(fmt.Sprintf(":%d", cfg.Server.HttpServer.Port)))
}
