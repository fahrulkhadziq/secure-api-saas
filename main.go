package main

import (
	"log"
	"os"
	"secure-api-saas/internal/config"
	"secure-api-saas/internal/db"
	"secure-api-saas/internal/graphql"
	"secure-api-saas/internal/routes"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, loading env vars from OS")
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	pg, err := db.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("postgres init: %v", err)
	}

	rds, err := db.NewRedis(cfg)
	if err != nil {
		log.Fatalf("redis init: %v", err)
	}

	if err := db.AutoMigrate(pg); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	graph, err := graphql.NewGraphQLService(pg, rds, cfg)
	if err != nil {
		log.Fatalf("graphql init: %v", err)
	}

	e := echo.New()
	e.Use(echomw.Logger())
	e.Use(echomw.Recover())

	// routes
	routes.SetupRoutes(e, graph, graph.Auth())

	// health
	e.GET("/", func(c echo.Context) error {
		return c.String(200, "Secure API SaaS (Go + Echo + GraphQL)")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("starting server on :%s", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
}
