package keycloak

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Nerzal/gocloak/v13"
	"iam-auth/internal/core/auth"
)

type Config struct {
	URL         string
	PublicURL   string
	AdminUser   string
	AdminPass   string
	AdminRealm  string
}

type Provider struct {
	GC         *gocloak.GoCloak
	cfg        Config
	token      *gocloak.JWT
	tokenMux   sync.RWMutex
	retryCount int
	retryWait  time.Duration
}

func NewProvider(cfg Config) (*Provider, error) {
	p := &Provider{
		GC:         gocloak.NewClient(cfg.URL),
		cfg:        cfg,
		retryCount: 15,
		retryWait:  2 * time.Second,
	}

	for i := 0; i < p.retryCount; i++ {
		if err := p.authenticate(context.Background()); err == nil {
			break
		}
		time.Sleep(p.retryWait)
	}

	go p.keepFresh()
	return p, nil
}

func (p *Provider) authenticate(ctx context.Context) error {
	token, err := p.GC.LoginAdmin(ctx, p.cfg.AdminUser, p.cfg.AdminPass, p.cfg.AdminRealm)
	if err != nil {
		return err
	}
	p.tokenMux.Lock()
	p.token = token
	p.tokenMux.Unlock()
	return nil
}

func (p *Provider) keepFresh() {
	for range time.Tick(45 * time.Second) {
		_ = p.authenticate(context.Background())
	}
}

func (p *Provider) GetAdminToken() string {
	p.tokenMux.RLock()
	defer p.tokenMux.RUnlock()
	if p.token == nil {
		return ""
	}
	return p.token.AccessToken
}

func (p *Provider) GetPublicURL() string   { return p.cfg.PublicURL }
func (p *Provider) GetInternalURL() string { return p.cfg.URL }

func (p *Provider) CreateRealm(ctx context.Context, params auth.CreateRealmParams) error {
	realmRep := gocloak.RealmRepresentation{
		Realm:       gocloak.StringP(params.ID),
		DisplayName: gocloak.StringP(params.DisplayName),
		Enabled:     gocloak.BoolP(true),
		SslRequired: gocloak.StringP("none"),
		LoginTheme:  gocloak.StringP(params.Theme),
	}
	_, err := p.GC.CreateRealm(ctx, p.GetAdminToken(), realmRep)
	if err != nil && !strings.Contains(err.Error(), "409") {
		return err
	}
	return nil
}

func (p *Provider) ListRealms(ctx context.Context) ([]auth.RealmInfo, error) {
	realms, err := p.GC.GetRealms(ctx, p.GetAdminToken())
	if err != nil {
		return nil, err
	}
	res := make([]auth.RealmInfo, 0, len(realms))
	for _, r := range realms {
		// Skip master realm as it's often internal
		if gocloak.PString(r.Realm) == "master" {
			continue
		}
		res = append(res, auth.RealmInfo{
			ID:          gocloak.PString(r.Realm),
			DisplayName: gocloak.PString(r.DisplayName),
			Enabled:     gocloak.PBool(r.Enabled),
			Attributes:  p.mapAttributes(r.Attributes),
		})
	}
	return res, nil
}

func (p *Provider) GetRealm(ctx context.Context, id string) (*auth.RealmInfo, error) {
	r, err := p.GC.GetRealm(ctx, p.GetAdminToken(), id)
	if err != nil {
		return nil, err
	}
	return &auth.RealmInfo{
		ID:          gocloak.PString(r.Realm),
		DisplayName: gocloak.PString(r.DisplayName),
		Enabled:     gocloak.PBool(r.Enabled),
		Attributes:  p.mapAttributes(r.Attributes),
	}, nil
}

func (p *Provider) mapAttributes(attr *map[string]string) map[string]string {
	if attr == nil {
		return nil
	}
	return *attr
}

func (p *Provider) CreateClient(ctx context.Context, realm string, params auth.CreateClientParams) (string, error) {
	clientRep := gocloak.Client{
		ClientID: gocloak.StringP(params.ClientID),
		Name:     gocloak.StringP(params.Name),
		Protocol:                     gocloak.StringP("openid-connect"),
		Enabled:                      gocloak.BoolP(true),
		DirectAccessGrantsEnabled:    gocloak.BoolP(true),
	}

	clientRep.PublicClient = gocloak.BoolP(params.Public)
	clientRep.RedirectURIs = &params.RedirectURIs
	
	if params.ForcePKCE {
		clientRep.Attributes = &map[string]string{"pkce.code.challenge.method": "S256"}
	}

	id, err := p.GC.CreateClient(ctx, p.GetAdminToken(), realm, clientRep)
	if err != nil && strings.Contains(err.Error(), "409") {
		clients, _ := p.GC.GetClients(ctx, p.GetAdminToken(), realm, gocloak.GetClientsParams{ClientID: gocloak.StringP(params.ClientID)})
		if len(clients) > 0 {
			return *clients[0].ID, nil
		}
	}
	return id, err
}

func (p *Provider) ListClients(ctx context.Context, realm string) ([]auth.ClientInfo, error) {
	clients, err := p.GC.GetClients(ctx, p.GetAdminToken(), realm, gocloak.GetClientsParams{})
	if err != nil {
		return nil, err
	}
	var res []auth.ClientInfo
	for _, c := range clients {
		res = append(res, auth.ClientInfo{
			ID:           gocloak.PString(c.ID),
			ClientID:     gocloak.PString(c.ClientID),
			Name:         gocloak.PString(c.Name),
			Public:       gocloak.PBool(c.PublicClient),
			RedirectURIs: gocloak.PStringSlice(c.RedirectURIs),
		})
	}
	return res, nil
}

func (p *Provider) UpdateClient(ctx context.Context, realm string, internalID string, params auth.CreateClientParams) error {
	clientRep := gocloak.Client{
		ID:       gocloak.StringP(internalID),
		ClientID: gocloak.StringP(params.ClientID),
	}
	clientRep.PublicClient = gocloak.BoolP(params.Public)
	clientRep.RedirectURIs = &params.RedirectURIs

	return p.GC.UpdateClient(ctx, p.GetAdminToken(), realm, clientRep)
}

func (p *Provider) GetClientSecret(ctx context.Context, realm, internalID string) (string, error) {
	resp, err := p.GC.GetClientSecret(ctx, p.GetAdminToken(), realm, internalID)
	if err != nil {
		return "", err
	}
	return *resp.Value, nil
}

func (p *Provider) CreateIdentityProvider(ctx context.Context, realm string, params auth.IDPParams) error {
	config := params.Config
	if config == nil {
		config = make(map[string]string)
	}
	idp := gocloak.IdentityProviderRepresentation{
		Alias:       gocloak.StringP(params.Alias),
		DisplayName: gocloak.StringP(params.DisplayName),
		ProviderID:  gocloak.StringP(params.ProviderID),
		Enabled:     gocloak.BoolP(true),
		Config:      &config,
	}
	_, err := p.GC.CreateIdentityProvider(ctx, p.GetAdminToken(), realm, idp)
	if err != nil && strings.Contains(err.Error(), "409") {
		return nil // Identity Provider already exists
	}
	return err
}

func (p *Provider) UpsertIdentity(ctx context.Context, realm string, data auth.IdentityData) error {
	userRep := gocloak.User{
		Username:      gocloak.StringP(data.Username),
		Email:         gocloak.StringP(data.Email),
		FirstName:     gocloak.StringP(data.Username), // Required by Keycloak User Profile schema in propass-auth
		LastName:      gocloak.StringP("User"),
		Enabled:       gocloak.BoolP(true),
		EmailVerified: gocloak.BoolP(true),
		RequiredActions: &[]string{}, // Try to clear at creation
	}

	token := p.GetAdminToken()
	userID, err := p.GC.CreateUser(ctx, token, realm, userRep)
	
	if err != nil {
		if strings.Contains(err.Error(), "409") {
			// User exists, find ID
			users, _ := p.GC.GetUsers(ctx, token, realm, gocloak.GetUsersParams{Username: gocloak.StringP(data.Username)})
			if len(users) > 0 {
				userID = gocloak.PString(users[0].ID)
			}
		} else {
			return err
		}
	}

	// Double check we have the ID (CreateUser might return it, or we fetched it for 409)
	if userID == "" {
		users, _ := p.GC.GetUsers(ctx, token, realm, gocloak.GetUsersParams{Username: gocloak.StringP(data.Username)})
		if len(users) > 0 {
			userID = gocloak.PString(users[0].ID)
		}
	}

	if userID == "" {
		return fmt.Errorf("could not resolve userID for username %s", data.Username)
	}

	// 1. Set Password
	if data.Password != "" {
		if err := p.GC.SetPassword(ctx, token, userID, realm, data.Password, false); err != nil {
			return err
		}
	}

	// 2. ABSOLUTE CLEANUP: Keycloak might re-add required actions after SetPassword.
	// We call UpdateUser explicitly at the very end to wipe everything.
	updateRep := gocloak.User{
		ID:              gocloak.StringP(userID),
		FirstName:       gocloak.StringP(data.Username),
		LastName:        gocloak.StringP("User"),
		EmailVerified:   gocloak.BoolP(true),
		Enabled:         gocloak.BoolP(true),
		RequiredActions: &[]string{}, 
	}
	
	err = p.GC.UpdateUser(ctx, token, realm, updateRep)
	if err != nil {
		fmt.Printf("[KEYCLOAK] UpdateUser failed for %s: %v\n", data.Username, err)
	} else {
		fmt.Printf("[KEYCLOAK] Successfully updated and cleared actions for %s\n", data.Username)
	}
	return err
}

func (p *Provider) ListIdentities(ctx context.Context, realm string) ([]auth.IdentityData, error) {
	users, err := p.GC.GetUsers(ctx, p.GetAdminToken(), realm, gocloak.GetUsersParams{})
	if err != nil {
		return nil, err
	}

	res := make([]auth.IdentityData, 0, len(users))
	for _, u := range users {
		res = append(res, auth.IdentityData{
			Username: gocloak.PString(u.Username),
			Email:    gocloak.PString(u.Email),
		})
	}
	return res, nil
}
