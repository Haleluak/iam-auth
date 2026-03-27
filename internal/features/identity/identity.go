package identity

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"iam-auth/internal/core/auth"
	"iam-auth/internal/errors"
	"iam-auth/internal/response"
)

type Identity struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password,omitempty"`
}

type Service struct {
	auth     auth.AuthEngine
	hubRealm string
}

func NewService(auth auth.AuthEngine, hubRealm string) *Service {
	return &Service{auth: auth, hubRealm: hubRealm}
}

func (s *Service) List(ctx context.Context, realm string) ([]Identity, error) {
	users, err := s.auth.ListIdentities(ctx, realm)
	if err != nil {
		return nil, err
	}

	res := make([]Identity, 0, len(users))
	for _, u := range users {
		res = append(res, Identity{
			Username: u.Username,
			Email:    u.Email,
		})
	}
	return res, nil
}

func (s *Service) Register(ctx context.Context, realm string, id *Identity) error {
	return s.auth.UpsertIdentity(ctx, realm, auth.IdentityData{
		Username: id.Username,
		Email:    id.Email,
		Password: id.Password,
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
	rg.POST("/identities/:realm", h.Register)
	rg.GET("/identities/:realm", h.List)
}

func (h *Handler) List(c *gin.Context) {
	realm := c.Param("realm")
	if realm == "global" {
		realm = h.svc.hubRealm
	}

	res, err := h.svc.List(c, realm)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "OK", res)
}

func (h *Handler) Register(c *gin.Context) {
	realm := c.Param("realm")
	if realm == "global" {
		realm = h.svc.hubRealm
	}

	var req Identity
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, errors.NewBadRequest(err.Error()))
		return
	}

	if err := h.svc.Register(c, realm, &req); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "SUCCESS", gin.H{"username": req.Username, "realm": realm})
}
