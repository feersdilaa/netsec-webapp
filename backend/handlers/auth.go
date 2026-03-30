package handlers

import (
	"net/http"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/labstack/echo/v4"
	"golang.org/x/oauth2"

	"oidc-client/config"
	"oidc-client/services"
	"oidc-client/utils"
)

// AuthHandler contains dependencies for authentication-related routes.
type AuthHandler struct {
	OIDCService *services.OIDCService
	Config      *config.Config
}

// NewAuthHandler creates a new auth handler with the given oidc service and config.
func NewAuthHandler(oidcSvc *services.OIDCService, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		OIDCService: oidcSvc,
		Config:      cfg,
	}
}

// Login generates state and nonce, stores them in cookies, and redirects
// the user to the oidc provider's authorization endpoint.
func (h *AuthHandler) Login(c echo.Context) error {
	state, err := utils.GenerateRandomString(16)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to generate state",
		})
	}

	nonce, err := utils.GenerateRandomString(16)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to generate nonce",
		})
	}

	// store state and nonce in http-only cookies for validation on callback
	utils.SetCookie(c, "oidc_state", state, 300, h.Config.CookieDomain)
	utils.SetCookie(c, "oidc_nonce", nonce, 300, h.Config.CookieDomain)

	// build the authorization url and redirect user to idp
	authURL := h.OIDCService.OAuth2Config.AuthCodeURL(
		state,
		oidc.Nonce(nonce),
		oauth2.AccessTypeOffline,
	)

	return c.Redirect(http.StatusFound, authURL)
}

// Callback handles the redirect from the oidc provider after user authentication.
// it validates the state, exchanges the authorization code for tokens,
// verifies the id token, checks the nonce, and stores the session.
func (h *AuthHandler) Callback(c echo.Context) error {
	// read code and state from query parameters
	code := c.QueryParam("code")
	state := c.QueryParam("state")

	if code == "" || state == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "missing code or state parameter",
		})
	}

	// validate state against the stored cookie value (csrf protection)
	storedState := utils.GetCookieValue(c, "oidc_state")
	if storedState == "" || storedState != state {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid state parameter",
		})
	}

	// exchange authorization code for tokens
	oauth2Token, err := h.OIDCService.OAuth2Config.Exchange(c.Request().Context(), code)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to exchange authorization code",
		})
	}

	// extract the raw id token from the oauth2 token response
	rawIDToken, ok := oauth2Token.Extra("id_token").(string)
	if !ok {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "id_token not found in token response",
		})
	}

	// verify the id token signature and claims
	idToken, err := h.OIDCService.Verifier.Verify(c.Request().Context(), rawIDToken)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to verify id token",
		})
	}

	// validate the nonce from the id token matches what we stored
	storedNonce := utils.GetCookieValue(c, "oidc_nonce")
	if idToken.Nonce != storedNonce {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid nonce",
		})
	}

	// store the raw id token in a session cookie
	utils.SetCookie(c, "session_token", rawIDToken, 3600, h.Config.CookieDomain)

	// clean up the temporary state and nonce cookies
	utils.ClearCookie(c, "oidc_state", h.Config.CookieDomain)
	utils.ClearCookie(c, "oidc_nonce", h.Config.CookieDomain)

	// redirect to the frontend profile page
	return c.Redirect(http.StatusFound, h.Config.FrontendURL+"/profile")
}

// Logout clears the session cookie and returns a success message.
func (h *AuthHandler) Logout(c echo.Context) error {
	utils.ClearCookie(c, "session_token", h.Config.CookieDomain)

	return c.JSON(http.StatusOK, map[string]string{
		"message": "logged out",
	})
}
