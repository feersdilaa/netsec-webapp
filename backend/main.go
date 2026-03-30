package main

import (
	"context"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"oidc-client/config"
	"oidc-client/routes"
	"oidc-client/services"
)

func main() {
	// load configuration from .env file
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// initialize the oidc provider via discovery
	ctx := context.Background()
	oidcSvc, err := services.NewOIDCService(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to initialize oidc provider: %v", err)
	}

	log.Printf("oidc provider discovered: %s", cfg.OidcIssuerURL)

	// create echo instance
	e := echo.New()
	e.HideBanner = true

	// configure cors to allow frontend origin with credentials
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderContentType, echo.HeaderAccept},
		AllowCredentials: true,
	}))

	// request logger
	e.Use(middleware.Logger())

	// recover from panics
	e.Use(middleware.Recover())

	// register all routes
	routes.RegisterRoutes(e, oidcSvc, cfg)

	// start the server
	log.Printf("server starting on port %s", cfg.ServerPort)
	e.Logger.Fatal(e.Start(":" + cfg.ServerPort))
}
