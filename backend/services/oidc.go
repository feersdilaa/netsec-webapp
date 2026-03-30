package services

import (
	"context"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"oidc-client/config"
)

// OIDCService holds the oidc provider and oauth2 config for token operations.
type OIDCService struct {
	Provider     *oidc.Provider
	OAuth2Config *oauth2.Config
	Verifier     *oidc.IDTokenVerifier
}

// NewOIDCService initializes the oidc provider by performing discovery on the
// issuer url, then builds the oauth2 config and token verifier from it.
func NewOIDCService(ctx context.Context, cfg *config.Config) (*OIDCService, error) {
	provider, err := oidc.NewProvider(ctx, cfg.OidcIssuerURL)
	if err != nil {
		return nil, err
	}

	oauth2Config := &oauth2.Config{
		ClientID:     cfg.OidcClientID,
		ClientSecret: cfg.OidcClientSecret,
		RedirectURL:  cfg.OidcRedirectURI,
		Endpoint:     provider.Endpoint(),
		Scopes:       cfg.OidcScopes,
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: cfg.OidcClientID,
	})

	return &OIDCService{
		Provider:     provider,
		OAuth2Config: oauth2Config,
		Verifier:     verifier,
	}, nil
}
