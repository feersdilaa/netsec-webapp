package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"oidc-client/services"
	"oidc-client/utils"
)

// ProfileHandler contains dependencies for profile-related routes.
type ProfileHandler struct {
	OIDCService *services.OIDCService
}

// NewProfileHandler creates a new profile handler with the given oidc service.
func NewProfileHandler(oidcSvc *services.OIDCService) *ProfileHandler {
	return &ProfileHandler{
		OIDCService: oidcSvc,
	}
}

// UserClaims represents the set of claims extracted from the id token.
type UserClaims struct {
	Sub               string `json:"sub"`
	Name              string `json:"name"`
	PreferredUsername  string `json:"preferred_username"`
	GivenName         string `json:"given_name"`
	FamilyName        string `json:"family_name"`
	Email             string `json:"email"`
	EmailVerified     bool   `json:"email_verified"`
}

// GetProfile reads the session token from the cookie, verifies it,
// extracts user claims, and returns them as json.
func (h *ProfileHandler) GetProfile(c echo.Context) error {
	rawToken := utils.GetCookieValue(c, "session_token")
	if rawToken == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "not authenticated",
		})
	}

	// verify the stored id token is still valid
	idToken, err := h.OIDCService.Verifier.Verify(c.Request().Context(), rawToken)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": "invalid or expired token",
		})
	}

	// extract claims from the verified id token
	var claims UserClaims
	err = idToken.Claims(&claims)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to parse token claims",
		})
	}

	return c.JSON(http.StatusOK, claims)
}
