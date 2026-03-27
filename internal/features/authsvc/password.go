package authsvc

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"iam-auth/internal/core/authflow"
	"iam-auth/internal/errors"
)

// PasswordStrategy authenticates via Resource Owner Password Credentials (ROPC) grant.
//
// OAuth2 flow:
//
//	POST /realms/{realm}/protocol/openid-connect/token
//	grant_type=password&username=...&password=...&client_id=...
//
// ⚠️  ROPC is legacy in OAuth 2.1 — only use for trusted first-party apps.
type PasswordStrategy struct {
	oidcBaseURL string
	httpClient  *http.Client
}

func NewPasswordStrategy(oidcBaseURL string) *PasswordStrategy {
	return &PasswordStrategy{
		oidcBaseURL: oidcBaseURL,
		httpClient:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *PasswordStrategy) Name() string { return "password" }

func (s *PasswordStrategy) Authenticate(ctx context.Context, req *authflow.AuthRequest) (*authflow.AuthToken, error) {
	if req.Realm == "" || req.ClientID == "" {
		return nil, errors.NewBadRequest("realm and clientId are required")
	}
	if req.Username == "" || req.Password == "" {
		return nil, errors.NewBadRequest("username and password are required")
	}

	params := url.Values{
		"grant_type": {"password"},
		"client_id":  {req.ClientID},
		"username":   {req.Username},
		"password":   {req.Password},
		"scope":      {"openid email profile"},
	}
	if req.Scope != "" {
		params.Set("scope", req.Scope)
	}
	if req.ClientSecret != "" {
		params.Set("client_secret", req.ClientSecret)
	}

	return callTokenEndpoint(ctx, s.httpClient, buildTokenURL(s.oidcBaseURL, req.Realm), params)
}
