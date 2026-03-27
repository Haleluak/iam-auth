package auth

import (
	"context"
)

// AuthEngine defines the standard interface for an Identity and Access Management system.
// It is strictly focused on protocol-level operations (OIDC/OAuth2).
type AuthEngine interface {
	// Realm Management
	CreateRealm(ctx context.Context, params CreateRealmParams) error
	ListRealms(ctx context.Context) ([]RealmInfo, error)
	GetRealm(ctx context.Context, id string) (*RealmInfo, error)
	
	// Client Management
	CreateClient(ctx context.Context, realm string, params CreateClientParams) (string, error)
	ListClients(ctx context.Context, realm string) ([]ClientInfo, error)
	UpdateClient(ctx context.Context, realm string, internalID string, params CreateClientParams) error
	GetClientSecret(ctx context.Context, realm, internalID string) (string, error)
	
	// Identity Provider Brokering
	CreateIdentityProvider(ctx context.Context, realm string, params IDPParams) error
	
	// Identity Management
	UpsertIdentity(ctx context.Context, realm string, identity IdentityData) error
	ListIdentities(ctx context.Context, realm string) ([]IdentityData, error)
	
	// Metadata
	GetPublicURL() string
	GetInternalURL() string
}

type CreateRealmParams struct {
	ID          string
	DisplayName string
	Theme       string
	Attributes  map[string]string
}

type RealmInfo struct {
	ID          string
	DisplayName string
	Enabled     bool
	Attributes  map[string]string
}

type CreateClientParams struct {
	ClientID     string
	Name         string
	Public       bool
	ForcePKCE    bool
	RedirectURIs []string
	Attributes   map[string]any
}

type IDPParams struct {
	Alias       string
	DisplayName string
	ProviderID  string // e.g., "keycloak-oidc", "google"
	Config      map[string]string
}

type ClientInfo struct {
	ID           string   `json:"id"`
	ClientID     string   `json:"clientId"`
	Name         string   `json:"name"`
	Public       bool     `json:"public"`
	RedirectURIs []string `json:"redirectURIs"`
}

type IdentityData struct {
	Username string
	Email    string
	Password string
	Metadata map[string]string
}
