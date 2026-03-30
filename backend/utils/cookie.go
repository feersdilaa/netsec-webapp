package utils

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// SetCookie creates and attaches an http-only cookie to the response.
func SetCookie(c echo.Context, name, value string, maxAge int, domain string) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		Domain:   domain,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	c.SetCookie(cookie)
}

// GetCookieValue reads a cookie value by name from the request.
// returns empty string if the cookie is not found.
func GetCookieValue(c echo.Context, name string) string {
	cookie, err := c.Cookie(name)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// ClearCookie removes a cookie by setting its max age to -1.
func ClearCookie(c echo.Context, name, domain string) {
	cookie := &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		Domain:   domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	c.SetCookie(cookie)
}
