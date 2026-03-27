package authsvc

import (
	"context"
	"fmt"
	"log"

	"iam-auth/internal/core/authflow"
	"iam-auth/internal/errors"
	"iam-auth/internal/features/organization"
)

// Service dispatches authentication requests to the correct strategy by name.
//
// To add a new auth method:
//  1. Implement authflow.AuthStrategy in this package (e.g. saml.go)
//  2. Pass it to NewService() in main.go — nothing else changes.
type Service struct {
	registry map[string]authflow.AuthStrategy
	oauth    *OAuthStrategy // held separately for URL building
	otp      *OTPStrategy   // held separately for RequestOTP flow
	orgSvc   *organization.Service
}

func NewService(orgSvc *organization.Service, ss ...authflow.AuthStrategy) *Service {
	svc := &Service{
		registry: make(map[string]authflow.AuthStrategy, len(ss)),
		orgSvc:   orgSvc,
	}
	for _, s := range ss {
		svc.registry[s.Name()] = s
		if otp, ok := s.(*OTPStrategy); ok {
			svc.otp = otp
		}
		if oauth, ok := s.(*OAuthStrategy); ok {
			svc.oauth = oauth
		}
	}
	return svc
}

// Authenticate dispatches to the right strategy by method name.
func (s *Service) Authenticate(ctx context.Context, method string, req *authflow.AuthRequest) (*authflow.AuthToken, error) {
	strategy, ok := s.registry[method]
	if !ok {
		supported := make([]string, 0, len(s.registry))
		for k := range s.registry {
			supported = append(supported, k)
		}
		return nil, errors.NewBadRequest(
			fmt.Sprintf("unsupported auth method '%s'. Supported: %v", method, supported),
		)
	}

	// Handle SSO Hub flow for OAuth method
	if method == "oauth" {
		org, _ := s.orgSvc.GetOrganization(ctx, req.Realm)
		if org != nil && org.EnableSSO && org.HubRealm != "" {
			log.Printf("[AUTH] Detected SSO Organization: %s. Redirecting to Hub: %s", req.Realm, org.HubRealm)
			
			// 1. Exchange code at Hub to get Hub Access Token
			hubRealm, brokerClientID, secret, err := s.orgSvc.GetBrokerSecret(ctx, req.Realm)
			if err != nil {
				return nil, err
			}

			hubReq := *req
			hubReq.Realm = hubRealm
			hubReq.ClientID = brokerClientID
			hubReq.ClientSecret = secret // Broker is confidential

			log.Printf("[AUTH] Exchanging code at Hub. Realm: %s, Client: %s, Verifier: %s", hubRealm, brokerClientID, hubReq.CodeVerifier)
			hubToken, err := strategy.Authenticate(ctx, &hubReq)
			if err != nil {
				return nil, fmt.Errorf("SSO Hub exchange failed (Realm: %s, Client: %s): %w", hubRealm, brokerClientID, err)
			}

			log.Printf("[AUTH] Hub exchange successful. Performing Token Exchange at Tenant: %s", req.Realm)
			// 2. Perform Token Exchange at Tenant to get local token
			tenantToken, err := s.oauth.ExchangeExternalToken(ctx, req.Realm, req.ClientID, hubToken.AccessToken, "corporate-idp")
			if err != nil {
				return nil, fmt.Errorf("Tenant token exchange failed: %w", err)
			}
			return tenantToken, nil
		}
	}

	return strategy.Authenticate(ctx, req)
}

// RequestOTP triggers OTP generation + delivery.
func (s *Service) RequestOTP(ctx context.Context, email, realm string) error {
	if s.otp == nil {
		return errors.NewBadRequest("OTP strategy is not registered")
	}
	return s.otp.RequestOTP(ctx, email, realm)
}

// GetAuthorizeURL returns the OIDC authorization URL for SSO.
func (s *Service) GetAuthorizeURL(ctx context.Context, realm, clientId, redirectUri, idpHint string) (string, string, error) {
	if s.oauth == nil {
		return "", "", errors.NewBadRequest("OAuth strategy is not registered")
	}

	targetRealm := realm
	targetClientId := clientId

	// If it's an SSO Organization, redirect to the Hub instead
	org, _ := s.orgSvc.GetOrganization(ctx, realm)
	if org != nil && org.EnableSSO && org.HubRealm != "" {
		targetRealm = org.HubRealm
		targetClientId = realm + "-broker"
		// When going to the Hub, we don't need the internal idpHint 
		// because we ARE going to the Hub.
		idpHint = "" 
	}

	verifier, challenge := s.oauth.GeneratePKCE()
	url := s.oauth.BuildAuthorizeURL(targetRealm, targetClientId, redirectUri, challenge, idpHint)
	return url, verifier, nil
}
