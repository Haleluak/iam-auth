package authflow

import "context"

// AuthToken represents a standard OIDC token response.
// Field names intentionally match the OAuth2/OIDC spec (snake_case).
type AuthToken struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token,omitempty"`
	ExpiresIn        int    `json:"expires_in"`
	RefreshExpiresIn int    `json:"refresh_expires_in,omitempty"`
	TokenType        string `json:"token_type"`
	IDToken          string `json:"id_token,omitempty"`
	Scope            string `json:"scope,omitempty"`
	SessionState     string `json:"session_state,omitempty"`
}

// AuthRequest is the unified input struct for all strategies.
// Each strategy reads only the fields it needs; unused fields are ignored.
type AuthRequest struct {
	Realm        string `json:"realm"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret,omitempty"`

	// ── Password Strategy fields ──────────────────────────────────────
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`

	// ── OAuth Code Strategy fields (Auth Code + PKCE) ─────────────────
	Code         string `json:"code,omitempty"`
	RedirectURI  string `json:"redirectUri,omitempty"`
	CodeVerifier string `json:"codeVerifier,omitempty"` // PKCE: S256

	// ── OTP Strategy fields ───────────────────────────────────────────
	Email   string `json:"email,omitempty"`
	OTPCode string `json:"otpCode,omitempty"`

	// ── Common fields ──────────────────────────────────────────────
	Scope string `json:"scope,omitempty"`
}

// AuthStrategy is the core interface every auth method must implement.
// Adding a new auth method = implementing this interface + wiring in main.go.
type AuthStrategy interface {
	// Name returns the unique method identifier used in HTTP dispatch (e.g. "password").
	Name() string

	// Authenticate performs the full auth flow and returns a token.
	Authenticate(ctx context.Context, req *AuthRequest) (*AuthToken, error)
}
