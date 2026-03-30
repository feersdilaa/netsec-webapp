package routes

import (
	"github.com/labstack/echo/v4"

	"oidc-client/config"
	"oidc-client/handlers"
	"oidc-client/services"
)

// RegisterRoutes sets up all api routes on the echo instance.
func RegisterRoutes(e *echo.Echo, oidcSvc *services.OIDCService, cfg *config.Config) {
	authHandler := handlers.NewAuthHandler(oidcSvc, cfg)
	profileHandler := handlers.NewProfileHandler(oidcSvc)

	api := e.Group("/api")

	// authentication routes
	api.GET("/login", authHandler.Login)
	api.GET("/auth/callback", authHandler.Callback)
	api.POST("/logout", authHandler.Logout)

	// profile route
	api.GET("/profile", profileHandler.GetProfile)
}
