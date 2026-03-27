package graphql

import (
	"context"
	"secure-api-saas/internal/config"
	"secure-api-saas/internal/repository"
	"secure-api-saas/internal/service"

	"github.com/graphql-go/handler"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type GraphQLService struct {
	handler       *handler.Handler
	auth          *service.AuthService
	tenantService *service.TenantService
}

func NewGraphQLService(dbService *gorm.DB, rdb *redis.Client, cfg *config.Config) (*GraphQLService, error) {
	userRepo := repository.NewUserRepository(dbService)
	authService := service.NewAuthService(userRepo, rdb, cfg)

	tenantRepo := repository.NewTenantRepository(dbService)
	planRepo := repository.NewPlanRepository(dbService)
	subRepo := repository.NewSubscriptionRepository(dbService)
	tenantService := service.NewTenantService(tenantRepo, planRepo, subRepo)

	schema, err := NewSchema(authService, tenantService)
	if err != nil {
		return nil, err
	}

	h := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	return &GraphQLService{handler: h, auth: authService}, nil
}

func (g *GraphQLService) Handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := context.WithValue(c.Request().Context(), "auth_service", g.auth)
		if actor := c.Get("actor"); actor != nil {
			ctx = context.WithValue(ctx, "actor", actor)
		}

		g.handler.ContextHandler(ctx, c.Response(), c.Request())
		return nil
	}
}

func (g *GraphQLService) Auth() *service.AuthService {
	return g.auth
}
