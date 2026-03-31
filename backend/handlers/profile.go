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
	Sub              string `json:"sub"`
	Name             string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
	GivenName        string `json:"given_name"`
	FamilyName       string `json:"family_name"`
	Email            string `json:"email"`
	EmailVerified    bool   `json:"email_verified"`
}

// TokenMeta holds additional metadata extracted from the id token itself,
// such as timestamps, jwt id, and session id.
type TokenMeta struct {
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	IssuedAt int64  `json:"iat"`
	Expiry   int64  `json:"exp"`
	AuthTime int64  `json:"auth_time"`
	Nonce    string `json:"nonce"`
	Jti      string `json:"jti"`
	Sid      string `json:"sid"`
}

// ProfileResponse combines user identity claims with token-level metadata
// for a comprehensive profile display.
type ProfileResponse struct {
	Claims    UserClaims `json:"claims"`
	TokenMeta TokenMeta  `json:"token_meta"`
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

	// extract user identity claims from the verified id token
	var claims UserClaims
	err = idToken.Claims(&claims)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to parse token claims",
		})
	}

	// extract additional token metadata (jti, sid, auth_time) from raw claims
	var rawClaims map[string]interface{}
	err = idToken.Claims(&rawClaims)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "failed to parse raw claims",
		})
	}

	// build audience string from the id token
	audience := ""
	if len(idToken.Audience) > 0 {
		audience = idToken.Audience[0]
	}

	tokenMeta := TokenMeta{
		Issuer:   idToken.Issuer,
		Audience: audience,
		IssuedAt: idToken.IssuedAt.Unix(),
		Expiry:   idToken.Expiry.Unix(),
		Nonce:    idToken.Nonce,
	}

	// extract optional claims that may not always be present
	if v, ok := rawClaims["auth_time"]; ok {
		if f, ok := v.(float64); ok {
			tokenMeta.AuthTime = int64(f)
		}
	}
	if v, ok := rawClaims["jti"]; ok {
		if s, ok := v.(string); ok {
			tokenMeta.Jti = s
		}
	}
	if v, ok := rawClaims["sid"]; ok {
		if s, ok := v.(string); ok {
			tokenMeta.Sid = s
		}
	}

	return c.JSON(http.StatusOK, ProfileResponse{
		Claims:    claims,
		TokenMeta: tokenMeta,
	})
}
