package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/anton-chornobai/beton.git/internal/config"
	"github.com/anton-chornobai/beton.git/internal/http/routes"

	ordersApp "github.com/anton-chornobai/beton.git/internal/modules/orders/application"
	ordersRepo "github.com/anton-chornobai/beton.git/internal/modules/orders/infra"
	productService "github.com/anton-chornobai/beton.git/internal/modules/product/application"
	productRepo "github.com/anton-chornobai/beton.git/internal/modules/product/infra/postgres"

	"github.com/anton-chornobai/beton.git/internal/modules/auth/application"
	"github.com/anton-chornobai/beton.git/internal/modules/auth/infra"
	userrepo "github.com/anton-chornobai/beton.git/internal/modules/auth/infra/postgres/user"

	service "github.com/anton-chornobai/beton.git/internal/modules/contact/application"
	userContactRepo "github.com/anton-chornobai/beton.git/internal/modules/contact/infra"

	jwtmanager "github.com/anton-chornobai/beton.git/internal/modules/auth/infra/jwt"

	userapplication "github.com/anton-chornobai/beton.git/internal/modules/user/application"
	userpostgres "github.com/anton-chornobai/beton.git/internal/modules/user/infra/postgres"

	s3storage "github.com/anton-chornobai/beton.git/internal/modules/product/infra/image_storage"
	awsservice "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func App(db *sql.DB, cfg *config.Config) http.Handler {
	ctx := context.Background()
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	passwordHasher := &infra.PasswordHasher{}
	verificationCodeManager := &infra.VerificationaCodeManager{}
	tokenManager := jwtmanager.NewTokenService()

	authRepo := &userrepo.UserRepository{DB: db}
	authSvc := application.NewUserService(authRepo, tokenManager, passwordHasher, log, verificationCodeManager)

	userQueryRepo := &userpostgres.UserRepository{DB: db}
	userQuerySvc := userapplication.NewUserService(userQueryRepo)

	imageStorage, err := NewS3Storage(ctx, cfg)
	if err != nil {
		log.Error("failed to initialize S3 storage", "error", err)
		panic(err)
	}

	productRepository := &productRepo.ProductRepository{DB: db}
	productSvc, err := productService.NewProductService(productRepository, imageStorage, log, cfg.S3.CloudFrontURL)
	if err != nil {
		log.Error("failed to create product service", "error", err)
		panic(err)
	}

	ordersRepository := &ordersRepo.OrdersRepository{DB: db}
	orderSvc := ordersApp.NewOrderService(ordersRepository, log)

	userContactRepository := &userContactRepo.UserContactRepository{DB: db}
	userContactSvc := service.NewUserContactService(userContactRepository)

	router := routes.SetUpRoutes(log, authSvc, userQuerySvc, orderSvc, productSvc, *userContactSvc)

	return router
}

func NewS3Storage(ctx context.Context, cfg *config.Config) (*s3storage.S3Storage, error) {
	awsCfg, err := awsservice.LoadDefaultConfig(
		ctx, awsservice.WithRegion(cfg.S3.Region),
	)
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}

	client := s3.NewFromConfig(awsCfg)

	return s3storage.NewS3Storage(client, cfg.S3.Bucket, cfg.S3.CloudFrontURL), nil
}
