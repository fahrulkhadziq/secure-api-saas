package routes

import (
	"net/http"
	"secure-api-saas/internal/graphql"
	"secure-api-saas/internal/middleware"
	"secure-api-saas/internal/service"

	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo, gql *graphql.GraphQLService, auth *service.AuthService) {
	jwtMiddleware := middleware.JWT(auth)
	// Public GraphQL endpoint (auth handled per resolver)
	e.POST("/graphql", gql.Handler())
	// Optional: public introspection UI
	e.GET("/graphql", gql.Handler())

	e.POST("/auth/refresh", func(c echo.Context) error {
		var payload struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := c.Bind(&payload); err != nil || payload.RefreshToken == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "refresh_token required"})
		}
		pair, err := auth.RefreshTokens(payload.RefreshToken)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, pair)
	})

	e.POST("/auth/logout", func(c echo.Context) error {
		actor := c.Get("actor")
		if actor == nil {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthenticated"})
		}
		var payload struct {
			Token string `json:"token"`
		}
		if err := c.Bind(&payload); err != nil || payload.Token == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "token required"})
		}
		if err := auth.RevokeAccessToken(payload.Token); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusOK, map[string]interface{}{"revoked": true})
	}, jwtMiddleware)
}
