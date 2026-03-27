package organization

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"iam-auth/internal/core/auth"
	"iam-auth/internal/errors"
	"iam-auth/internal/response"
)

// Organization represents a group of users (tenant).
type Organization struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	DisplayName string    `json:"displayName"`
	Enabled     bool      `json:"enabled" gorm:"default:true"`
	EnableSSO   bool      `json:"enableSSO"`
	HubRealm    string    `json:"hubRealm"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	
	// Extension point: Metadata for project-specific data
	Metadata map[string]string `json:"metadata" gorm:"serializer:json"`
}

type Service struct {
	auth       auth.AuthEngine
	brokerCfg  BrokerConfig
}

type BrokerConfig struct {
	DefaultHubRealm string
	IdentityAlias   string
	BaseAuthURL     string // Internal URL (e.g. http://keycloak:8080)
	BasePublicURL   string // Public URL (e.g. http://localhost:8080)
}

func NewService(auth auth.AuthEngine, bCfg BrokerConfig) *Service {
	return &Service{
		auth:      auth,
		brokerCfg: bCfg,
	}
}

// allow alphanumeric, hyphens, underscores and dots.
var idRegex = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

func (s *Service) CreateOrganization(ctx context.Context, id, displayName string, enableSSO bool, hubRealm string, extraMetadata map[string]string) (*Organization, error) {
	id = strings.TrimSpace(id)
	if id == "" || !idRegex.MatchString(id) {
		return nil, errors.NewBadRequest("INVALID_ID_FORMAT: ID must be alphanumeric and can contain dots, dashes, or underscores (e.g., 'acme-corp', 'lab.01')")
	}

	// 1. Check persistence (directly from AuthEngine)
	existing, _ := s.auth.GetRealm(ctx, id)
	if existing != nil {
		return nil, errors.NewConflict(fmt.Sprintf("Organization '%s' already exists", id))
	}

	org := &Organization{
		ID:          id,
		DisplayName: displayName,
		Enabled:     true,
		EnableSSO:   enableSSO,
		Metadata:    extraMetadata,
	}

	// 2. Provision Auth Realm
	realmAttrs := map[string]string{
		"enable_sso": fmt.Sprintf("%t", enableSSO),
	}
	if enableSSO {
		if hubRealm == "" {
			hubRealm = s.brokerCfg.DefaultHubRealm
		}
		realmAttrs["hub_realm"] = hubRealm
	}

	err := s.auth.CreateRealm(ctx, auth.CreateRealmParams{
		ID:          org.ID,
		DisplayName: org.DisplayName,
		Theme:       "premium", // Premium glassmorphism theme
		Attributes:  realmAttrs,
	})
	if err != nil {
		return nil, errors.NewUpstreamFailure("AUTH", "REALM_PROVISION_FAILED", err)
	}

	// 3. Optional: Configure SSO Brokering if requested
	if enableSSO {
		if err := s.configureBrokering(ctx, id, hubRealm); err != nil {
			return nil, err
		}
	}

	// 5. Create Default Client
	_, _ = s.auth.CreateClient(ctx, org.ID, auth.CreateClientParams{
		ClientID:     org.ID + "-app",
		Public:       true,
		ForcePKCE:    true,
		RedirectURIs: []string{"*"}, // Should be narrowed down in production
	})

	return org, nil
}

func (s *Service) GetOrganization(ctx context.Context, id string) (*Organization, error) {
	res, err := s.auth.GetRealm(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Organization{
		ID:          res.ID,
		DisplayName: res.DisplayName,
		Enabled:     res.Enabled,
		EnableSSO:   res.Attributes["enable_sso"] == "true",
		HubRealm:    res.Attributes["hub_realm"],
	}, nil
}

func (s *Service) GetBrokerSecret(ctx context.Context, orgID string) (hubRealm string, clientID string, secret string, err error) {
	org, err := s.GetOrganization(ctx, orgID)
	if err != nil || org == nil || !org.EnableSSO || org.HubRealm == "" {
		return "", "", "", errors.NewBadRequest("Organization does not have SSO enabled")
	}

	hubRealm = org.HubRealm
	clientID = orgID + "-broker"

	clients, err := s.auth.ListClients(ctx, hubRealm)
	if err != nil {
		return "", "", "", err
	}

	var internalID string
	for _, c := range clients {
		if c.ClientID == clientID {
			internalID = c.ID
			break
		}
	}

	if internalID == "" {
		return "", "", "", errors.NewNotFound("Broker Client", clientID)
	}

	secret, err = s.auth.GetClientSecret(ctx, hubRealm, internalID)
	return hubRealm, clientID, secret, err
}

func (s *Service) List(ctx context.Context) ([]Organization, error) {
	realms, err := s.auth.ListRealms(ctx)
	if err != nil {
		return nil, err
	}
	
	res := make([]Organization, 0, len(realms))
	for _, r := range realms {
		res = append(res, Organization{
			ID:          r.ID,
			DisplayName: r.DisplayName,
			Enabled:     r.Enabled,
			EnableSSO:   r.Attributes["enable_sso"] == "true",
			HubRealm:    r.Attributes["hub_realm"],
		})
	}
	return res, nil
}

func (s *Service) configureBrokering(ctx context.Context, orgID, hubRealm string) error {
	brokerClientID := orgID + "-broker"
	callback := fmt.Sprintf("%s/realms/%s/broker/%s/endpoint", s.auth.GetPublicURL(), orgID, s.brokerCfg.IdentityAlias)

	// Register this Org as a client in the Hub realm.
	// This is a CONFIDENTIAL client authenticated by client_secret — NOT PKCE.
	// PKCE is for public clients (no secret). Using both is invalid and causes
	// Keycloak to return "PKCE Method not supported: null".
	// PKCE *is* used on the IDP side (org realm → hub), configured below in CreateIdentityProvider.
	hubClientID, err := s.auth.CreateClient(ctx, hubRealm, auth.CreateClientParams{
		ClientID:     brokerClientID,
		Name:         "SSO Broker for " + orgID,
		Public:       false, // Confidential: uses client_secret
		ForcePKCE:    false, // MUST be false for confidential clients
		RedirectURIs: []string{callback, "http://localhost:5173/*", "http://localhost:5174/*"},
	})
	if err != nil {
		return err
	}

	secret, err := s.auth.GetClientSecret(ctx, hubRealm, hubClientID)
	if err != nil {
		return err
	}

	// Calculate Hub endpoints
	authURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/auth", s.brokerCfg.BasePublicURL, hubRealm)
	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", s.brokerCfg.BaseAuthURL, hubRealm)
	issuerURL := fmt.Sprintf("%s/realms/%s", s.brokerCfg.BasePublicURL, hubRealm)

	// Configure the Hub as an Identity Provider for this Org realm.
	// The org realm INITIATES the flow toward the Hub using PKCE S256 —
	// this is the correct placement of PKCE (public-client behavior from IDP's perspective).
	return s.auth.CreateIdentityProvider(ctx, orgID, auth.IDPParams{
		Alias:       s.brokerCfg.IdentityAlias,
		DisplayName: "Corporate SSO via " + hubRealm,
		ProviderID:  "keycloak-oidc",
		Config: map[string]string{
			"clientId":                brokerClientID,
			"clientSecret":            secret,
			"authorizationUrl":        authURL,
			"tokenUrl":                tokenURL,
			"issuer":                  issuerURL,
			"trustEmail":              "true",
			// PKCE is configured HERE (client-side): the org realm uses PKCE
			// when redirecting users to the Hub for authentication.
			"pkceEnabled":             "true",
			"pkceMethod":              "S256",
			"validateSignature":       "true",
			"useJwksUrl":              "true",
			"jwksUrl":                 fmt.Sprintf("%s/realms/%s/protocol/openid-connect/certs", s.brokerCfg.BaseAuthURL, hubRealm),
		},
	})
}

// --- Handler ---

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	group := rg.Group("/organizations")
	{
		group.POST("", h.Create)
		group.GET("", h.List)
		group.GET("/:id", h.Get)
		group.GET("/:id/clients", h.ListClients)
		group.GET("/:id/clients/:clientId/secret", h.GetClientSecret)
		group.PATCH("/:id/clients/:clientId", h.UpdateClient)
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req struct {
		ID          string            `json:"id" binding:"required"`
		DisplayName string            `json:"displayName" binding:"required"`
		EnableSSO   bool              `json:"enableSSO"`
		HubRealm    string            `json:"hubRealm"`
		Metadata    map[string]string `json:"metadata"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errors.NewBadRequest(fmt.Sprintf("INVALID_PAYLOAD: %v", err)))
		return
	}

	res, err := h.svc.CreateOrganization(c, req.ID, req.DisplayName, req.EnableSSO, req.HubRealm, req.Metadata)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "CREATED", res)
}

func (h *Handler) List(c *gin.Context) {
	res, err := h.svc.List(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "OK", res)
}

func (h *Handler) Get(c *gin.Context) {
	id := c.Param("id")
	org, err := h.svc.GetOrganization(c, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	if org == nil {
		response.Error(c, errors.NewNotFound("Organization", id))
		return
	}
	response.Success(c, http.StatusOK, "OK", org)
}

func (h *Handler) ListClients(c *gin.Context) {
	id := c.Param("id")
	res, err := h.svc.auth.ListClients(c, id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "OK", res)
}

func (h *Handler) GetClientSecret(c *gin.Context) {
	id := c.Param("id")
	clientId := c.Param("clientId")
	secret, err := h.svc.auth.GetClientSecret(c, id, clientId)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "OK", gin.H{"secret": secret})
}

func (h *Handler) UpdateClient(c *gin.Context) {
	id := c.Param("id")
	clientId := c.Param("clientId")
	var req struct {
		ClientID     string   `json:"clientId"`
		Public       bool     `json:"public"`
		RedirectURIs []string `json:"redirectURIs"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errors.NewBadRequest(fmt.Sprintf("INVALID_PAYLOAD: %v", err)))
		return
	}

	err := h.svc.auth.UpdateClient(c, id, clientId, auth.CreateClientParams{
		ClientID:     req.ClientID,
		Public:       req.Public,
		RedirectURIs: req.RedirectURIs,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "UPDATED", nil)
}
