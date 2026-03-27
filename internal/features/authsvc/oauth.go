package authsvc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"iam-auth/internal/core/authflow"
	"iam-auth/internal/errors"
)

// OAuthStrategy authenticates via Authorization Code Grant + PKCE (RFC 7636).
//
// Flow:
//  1. Frontend redirects user → Keycloak /auth?code_challenge=...
//  2. Keycloak redirects back → frontend receives `code`
//  3. Frontend calls POST /auth/token?method=oauth with code + code_verifier
//
// This is the RECOMMENDED flow for web/mobile SPAs.
type OAuthStrategy struct {
	oidcBaseURL   string // Internal (e.g. http://keycloak:8080)
	oidcPublicURL string // Public (e.g. http://localhost:8080)
	httpClient    *http.Client
}

func NewOAuthStrategy(oidcBaseURL, oidcPublicURL string) *OAuthStrategy {
	return &OAuthStrategy{
		oidcBaseURL:   oidcBaseURL,
		oidcPublicURL: oidcPublicURL,
		httpClient:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *OAuthStrategy) Name() string { return "oauth" }

func (s *OAuthStrategy) Authenticate(ctx context.Context, req *authflow.AuthRequest) (*authflow.AuthToken, error) {
	if req.Realm == "" || req.ClientID == "" {
		return nil, errors.NewBadRequest("realm and clientId are required")
	}
	if req.Code == "" || req.RedirectURI == "" {
		return nil, errors.NewBadRequest("code and redirectUri are required for oauth strategy")
	}

	params := url.Values{
		"grant_type":   {"authorization_code"},
		"client_id":    {req.ClientID},
		"code":         {req.Code},
		"redirect_uri": {req.RedirectURI},
		"scope":        {"openid email profile"},
	}
	if req.Scope != "" {
		params.Set("scope", req.Scope)
	}
	if req.CodeVerifier != "" {
		params.Set("code_verifier", req.CodeVerifier)
	}
	if req.ClientSecret != "" {
		params.Set("client_secret", req.ClientSecret)
	}

	return callTokenEndpoint(ctx, s.httpClient, buildTokenURL(s.oidcBaseURL, req.Realm), params)
}

func (s *OAuthStrategy) BuildAuthorizeURL(realm, clientId, redirectUri, challenge, idpHint string) string {
	u, _ := url.Parse(fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth", s.oidcPublicURL, realm))
	q := u.Query()
	q.Set("client_id", clientId)
	q.Set("redirect_uri", redirectUri)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	if challenge != "" {
		q.Set("code_challenge", challenge)
		q.Set("code_challenge_method", "S256")
	}
	if idpHint != "" {
		q.Set("kc_idp_hint", idpHint)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// GeneratePKCE creates a new verifier and its S256 challenge.
func (s *OAuthStrategy) GeneratePKCE() (verifier, challenge string) {
	b := make([]byte, 32)
	rand.Read(b)
	verifier = base64.RawURLEncoding.EncodeToString(b)

	h := sha256.New()
	h.Write([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(h.Sum(nil))
	return verifier, challenge
}

// ExchangeExternalToken performs an OIDC Token Exchange (RFC 8693).
// It exchanges a token from an external IDP (e.g. the Hub) for a native token in the current realm.
func (s *OAuthStrategy) ExchangeExternalToken(ctx context.Context, realm, clientId, subjectToken, providerAlias string) (*authflow.AuthToken, error) {
	params := url.Values{
		"grant_type":           {"urn:ietf:params:oauth:grant-type:token-exchange"},
		"client_id":            {clientId},
		"subject_token":        {subjectToken},
		"subject_token_type":   {"urn:ietf:params:oauth:token-type:access_token"},
		"subject_issuer":       {providerAlias},
	}

	return callTokenEndpoint(ctx, s.httpClient, buildTokenURL(s.oidcBaseURL, realm), params)
}
