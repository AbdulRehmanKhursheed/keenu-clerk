package svc

import (
	"context"
	"log"

	"github.com/keenu-one/k-one/backend/internal/config"
	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/middleware"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB

	MerchantZitadel *identity.Instance
	ConsumerZitadel *identity.Instance

	AuthMiddleware rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	ctx := context.Background()

	// Database
	db, err := gorm.Open(postgres.Open(c.DataSource), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Zitadel merchant instance (authorization + management API)
	merchantZ, err := identity.NewInstance(ctx, c.ZitadelMerchant)
	if err != nil {
		log.Fatalf("failed to init merchant Zitadel: %v", err)
	}

	// Zitadel consumer instance (optional — skip if not configured)
	var consumerZ *identity.Instance
	if c.ZitadelConsumer.Domain != "" {
		consumerZ, err = identity.NewInstance(ctx, c.ZitadelConsumer)
		if err != nil {
			log.Printf("WARN: consumer Zitadel not configured: %v", err)
		}
	}

	// Auth middleware: validates merchant Zitadel tokens via introspection
	authMW := middleware.NewAuthMiddleware(merchantZ.Middleware)

	return &ServiceContext{
		Config:          c,
		DB:              db,
		MerchantZitadel: merchantZ,
		ConsumerZitadel: consumerZ,
		AuthMiddleware:  authMW.Handle,
	}
}
