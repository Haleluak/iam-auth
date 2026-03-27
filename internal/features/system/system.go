package system

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"iam-auth/internal/core/auth"
	"iam-auth/internal/features/organization"
	"iam-auth/internal/response"
)

type Stats struct {
	UserCount    int     `json:"userCount"`
	OrgCount     int     `json:"orgCount"`
	SuccessRate  float64 `json:"successRate"`
	HealthStatus string  `json:"healthStatus"`
}

type Event struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
}

type Service struct {
	auth     auth.AuthEngine
	orgSvc   *organization.Service
	hubRealm string
}

func NewService(auth auth.AuthEngine, orgSvc *organization.Service, hubRealm string) *Service {
	return &Service{auth: auth, orgSvc: orgSvc, hubRealm: hubRealm}
}

func (s *Service) GetStats(ctx context.Context) (*Stats, error) {
	// Real User Count from Hub
	users, _ := s.auth.ListIdentities(ctx, s.hubRealm)
	
	// Real Org Count
	orgs, _ := s.orgSvc.List(ctx)

	return &Stats{
		UserCount:    len(users),
		OrgCount:     len(orgs),
		SuccessRate:  99.98, // In real world, fetch from metrics DB
		HealthStatus: "STABLE",
	}, nil
}

func (s *Service) GetEvents(ctx context.Context) ([]Event, error) {
	// Sample events - in real world fetch from Audit logs
	return []Event{
		{Title: "Engine Started", Description: "IAM Core Framework active", Severity: "info"},
		{Title: "Hub Linked", Description: "Connected to Keycloak Hub Realm", Severity: "info"},
	}, nil
}

// Handler
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	group := rg.Group("/system")
	{
		group.GET("/stats", h.GetStats)
		group.GET("/events", h.GetEvents)
		group.GET("/config", h.GetConfig)
	}
}

func (h *Handler) GetStats(c *gin.Context) {
	res, err := h.svc.GetStats(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "OK", res)
}

func (h *Handler) GetEvents(c *gin.Context) {
	res, err := h.svc.GetEvents(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, "OK", res)
}

func (h *Handler) GetConfig(c *gin.Context) {
	response.Success(c, http.StatusOK, "OK", gin.H{
		"hubRealm": h.svc.hubRealm,
	})
}
