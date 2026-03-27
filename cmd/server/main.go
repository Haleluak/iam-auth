package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"iam-auth/internal/config"
	"iam-auth/internal/features/authsvc"
	"iam-auth/internal/features/identity"
	"iam-auth/internal/features/organization"
	"iam-auth/internal/features/system"
	"iam-auth/internal/middleware"
	"iam-auth/internal/providers/keycloak"
	"iam-auth/internal/response"
	globalStore "iam-auth/internal/store"
)

func main() {
	cfg := config.LoadConfig()

	// 1. Persistence
	_, err := globalStore.ConnectDB(cfg.DatabaseDSN)
	if err != nil {
		log.Printf("[WARN] DB Connection failed: %v", err)
	}

	// 2. Auth Engine (Keycloak)
	authProvider, err := keycloak.NewProvider(keycloak.Config{
		URL:        cfg.AuthURL,
		PublicURL:  cfg.AuthPublicURL,
		AdminUser:  cfg.AuthAdminUser,
		AdminPass:  cfg.AuthAdminPass,
		AdminRealm: cfg.AuthAdminRealm,
	})
	if err != nil {
		log.Fatalf("[FATAL] Auth Provider failed: %v", err)
	}
	// 3. Services
	orgSvc := organization.NewService(authProvider, organization.BrokerConfig{
		DefaultHubRealm: cfg.HubRealm,
		IdentityAlias:   "corporate-idp",
		BaseAuthURL:     cfg.AuthURL,
		BasePublicURL:   cfg.AuthPublicURL,
	})
	identitySvc := identity.NewService(authProvider, cfg.HubRealm)
	systemSvc   := system.NewService(authProvider, orgSvc, cfg.HubRealm)

	// Auth — thêm strategy mới: tạo file mới trong authsvc/, NewService() thôi
	authSvc := authsvc.NewService(
		orgSvc,
		authsvc.NewPasswordStrategy(cfg.AuthURL),
		authsvc.NewOAuthStrategy(cfg.AuthURL, cfg.AuthPublicURL),
		authsvc.NewOTPStrategy(&authsvc.LogNotifier{}),
	)

	// 4. HTTP
	gin.SetMode(cfg.GinMode)
	engine := gin.New()
	engine.Use(middleware.RequestID(), middleware.SecurityHeaders(), middleware.Logger(), gin.Recovery())

	v1 := engine.Group("/api/v1")
	{
		organization.NewHandler(orgSvc).RegisterRoutes(v1)
		identity.NewHandler(identitySvc).RegisterRoutes(v1)
		system.NewHandler(systemSvc).RegisterRoutes(v1)
		authsvc.NewHandler(authSvc).RegisterRoutes(v1)
	}

	engine.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, "IAM Core is Online", gin.H{"status": "healthy"})
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("[CORE] IAM API listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] Server crash: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[INFO] Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[FATAL] Forced shutdown: %v", err)
	}
	log.Println("[INFO] Stopped")
}
