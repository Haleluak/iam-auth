package authsvc

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"iam-auth/internal/core/authflow"
	"iam-auth/internal/errors"
	"iam-auth/internal/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	group := rg.Group("/auth")
	{
		// GET /api/v1/auth/authorize?realm=...&clientId=...&redirectUri=...
		group.GET("/authorize", h.Authorize)

		// Single token endpoint — strategy is selected via ?method= query param.
		group.POST("/token", h.Token)

		// OTP-specific: request a code before authenticating.
		group.POST("/otp/request", h.RequestOTP)
	}
}

// Token godoc
//
//	@Summary     Authenticate and get a token
//	@Description Dispatches to the auth strategy specified by ?method=
//	@Tags        Auth
//	@Accept      json
//	@Produce     json
//	@Param       method  query   string              true  "Strategy: password | oauth | otp"
//	@Param       body    body    authflow.AuthRequest true  "Auth payload (fields vary by method)"
//	@Success     200     {object} authflow.AuthToken
//
//	Examples:
//	  Password:  POST /api/v1/auth/token?method=password
//	             {"realm":"acme","clientId":"acme-app","username":"alice","password":"secret"}
//
//	  OAuth:     POST /api/v1/auth/token?method=oauth
//	             {"realm":"acme","clientId":"acme-app","code":"...","redirectUri":"...","codeVerifier":"..."}
//
//	  OTP:       POST /api/v1/auth/token?method=otp
//	             {"realm":"acme","clientId":"acme-app","email":"alice@acme.com","otpCode":"123456"}
func (h *Handler) Token(c *gin.Context) {
	method := c.Query("method")
	if method == "" {
		response.Error(c, errors.NewBadRequest("query param 'method' is required: password | oauth | otp"))
		return
	}

	var req authflow.AuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errors.NewBadRequest("invalid request body: "+err.Error()))
		return
	}

	// Try to get PKCE verifier from cookie (BFF Pattern - Priority)
	// Even if FE sends it, we prefer our secure cookie if it exists.
	if method == "oauth" {
		if v, err := c.Cookie("pkce_verifier"); err == nil && v != "" {
			req.CodeVerifier = v
		}
	}

	token, err := h.svc.Authenticate(c.Request.Context(), method, &req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "authenticated", token)
}

// RequestOTP godoc
//
//	POST /api/v1/auth/otp/request
//	{"email": "alice@acme.com", "realm": "acme"}
//
// Sends a 6-digit OTP to the provided email. The code is valid for 5 minutes.
// After receiving the code, call POST /api/v1/auth/token?method=otp to complete auth.
func (h *Handler) RequestOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
		Realm string `json:"realm" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errors.NewBadRequest(err.Error()))
		return
	}

	if err := h.svc.RequestOTP(c.Request.Context(), req.Email, req.Realm); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, "OTP sent", gin.H{
		"message": "OTP has been sent to " + req.Email,
		"ttl":     "5m",
		"hint":    "Call POST /api/v1/auth/token?method=otp with email + otpCode to complete login",
	})
}

// Authorize godoc
//
//	GET /api/v1/auth/authorize?realm=...&clientId=...&redirectUri=...&challenge=...&idpHint=...
//
// Returns an OIDC authorization URL for the specified parameters.
func (h *Handler) Authorize(c *gin.Context) {
	realm := c.Query("realm")
	clientId := c.Query("clientId")
	redirectUri := c.Query("redirectUri")
	idpHint := c.Query("idpHint")

	if realm == "" || clientId == "" || redirectUri == "" {
		response.Error(c, errors.NewBadRequest("realm, clientId, and redirectUri are required"))
		return
	}

	url, verifier, err := h.svc.GetAuthorizeURL(c.Request.Context(), realm, clientId, redirectUri, idpHint)
	if err != nil {
		response.Error(c, err)
		return
	}

	// Set the PKCE verifier in a secure HttpOnly cookie
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("pkce_verifier", verifier, 600, "/", "", false, true)

	response.Success(c, http.StatusOK, "OK", gin.H{"url": url})
}
