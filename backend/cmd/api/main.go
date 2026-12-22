package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	attachmentHandler "projectsphere/backend/internal/attachments/handler"
	attachmentRepository "projectsphere/backend/internal/attachments/repository"
	attachmentRoutes "projectsphere/backend/internal/attachments/routes"
	attachmentService "projectsphere/backend/internal/attachments/service"
	"projectsphere/backend/internal/attachments/storage"
	auditAPI "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth/authorization"
	"projectsphere/backend/internal/auth/handler"
	"projectsphere/backend/internal/auth/middleware"
	"projectsphere/backend/internal/auth/repository"
	"projectsphere/backend/internal/auth/routes"
	"projectsphere/backend/internal/auth/service"
	"projectsphere/backend/internal/auth/token"
	"projectsphere/backend/internal/bootstrap"
	commentHandler "projectsphere/backend/internal/comments/handler"
	commentRepository "projectsphere/backend/internal/comments/repository"
	commentRoutes "projectsphere/backend/internal/comments/routes"
	commentService "projectsphere/backend/internal/comments/service"
	"projectsphere/backend/internal/config"
	dashboardHandler "projectsphere/backend/internal/dashboard/handler"
	dashboardRepository "projectsphere/backend/internal/dashboard/repository"
	dashboardRoutes "projectsphere/backend/internal/dashboard/routes"
	dashboardService "projectsphere/backend/internal/dashboard/service"
	"projectsphere/backend/internal/database"
	"projectsphere/backend/internal/health"
	notificationHandler "projectsphere/backend/internal/notifications/handler"
	notificationRepository "projectsphere/backend/internal/notifications/repository"
	notificationRoutes "projectsphere/backend/internal/notifications/routes"
	notificationService "projectsphere/backend/internal/notifications/service"
	"projectsphere/backend/internal/openapi"
	organizationHandler "projectsphere/backend/internal/organization/handler"
	organizationRepository "projectsphere/backend/internal/organization/repository"
	organizationRoutes "projectsphere/backend/internal/organization/routes"
	organizationService "projectsphere/backend/internal/organization/service"
	platformAPI "projectsphere/backend/internal/platform"
	projectHandler "projectsphere/backend/internal/projects/handler"
	projectRepository "projectsphere/backend/internal/projects/repository"
	projectRoutes "projectsphere/backend/internal/projects/routes"
	projectService "projectsphere/backend/internal/projects/service"
	taskHandler "projectsphere/backend/internal/tasks/handler"
	taskRepository "projectsphere/backend/internal/tasks/repository"
	taskRoutes "projectsphere/backend/internal/tasks/routes"
	taskService "projectsphere/backend/internal/tasks/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("API server stopped", "error", err)
		os.Exit(1)
	}
}

func run() (runErr error) {
	dbConfig, err := config.LoadDatabaseConfig()
	if err != nil {
		return fmt.Errorf("load database configuration: %w", err)
	}
	authConfig, err := config.LoadAuthConfig()
	if err != nil {
		return fmt.Errorf("load authentication configuration: %w", err)
	}
	attachmentConfig, err := config.LoadAttachmentConfig()
	if err != nil {
		return fmt.Errorf("load attachment configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	connectCtx, cancelConnect := context.WithTimeout(ctx, dbConfig.ConnectTimeout)
	db, err := database.Connect(connectCtx, dbConfig)
	cancelConnect()
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			runErr = errors.Join(runErr, err)
		}
	}()
	if err := db.Verify(ctx); err != nil {
		return fmt.Errorf("database schema is not ready; run the migration command: %w", err)
	}
	superAdminConfig, err := bootstrap.LoadSuperAdminConfig()
	if err != nil {
		return fmt.Errorf("load initial Super Admin configuration: %w", err)
	}
	createdSuperAdmin, err := bootstrap.EnsureSuperAdmin(ctx, db.Client, superAdminConfig)
	if err != nil {
		return err
	}
	if createdSuperAdmin {
		slog.Info("created initial ProjectSphere Super Admin", "email", superAdminConfig.Email)
	}

	tokenManager, err := token.NewManager(authConfig.JWTSecret, authConfig.JWTIssuer, authConfig.JWTTTL)
	if err != nil {
		return fmt.Errorf("configure JWT manager: %w", err)
	}
	authService := service.New(repository.New(db.Client), tokenManager)
	authHandler := handler.New(authService)
	projectAuthorizer := authorization.New(db.Client)
	attachmentStorage, err := storage.NewLocal(attachmentConfig.StorageDir)
	if err != nil {
		return fmt.Errorf("configure local attachment storage: %w", err)
	}
	attachmentAPIService := attachmentService.New(
		attachmentRepository.New(db.Client),
		projectAuthorizer,
		attachmentStorage,
		attachmentConfig.MaxFileSizeBytes,
		attachmentConfig.AllowedContentTypes,
	)
	attachmentAPIHandler := attachmentHandler.New(attachmentAPIService, attachmentConfig.MaxFileSizeBytes)
	orgService := organizationService.New(organizationRepository.New(db.Client))
	orgHandler := organizationHandler.New(orgService)
	projectAPIService := projectService.New(projectRepository.New(db.Client), projectAuthorizer)
	projectAPIHandler := projectHandler.New(projectAPIService)
	taskAPIService := taskService.New(taskRepository.New(db.Client), projectAuthorizer)
	taskAPIHandler := taskHandler.New(taskAPIService)
	commentAPIService := commentService.New(commentRepository.New(db.Client), projectAuthorizer)
	commentAPIHandler := commentHandler.New(commentAPIService)
	dashboardAPIService := dashboardService.New(dashboardRepository.New(db.Client), projectAuthorizer)
	dashboardAPIHandler := dashboardHandler.New(dashboardAPIService)
	notificationAPIService := notificationService.New(notificationRepository.New(db.Client))
	notificationAPIHandler := notificationHandler.New(notificationAPIService)
	auditRepository := auditAPI.New(db.Client)
	auditHandler := auditAPI.NewHandler(auditRepository)
	platformService := platformAPI.NewService(platformAPI.NewRepository(db.Client))
	platformHandler := platformAPI.New(platformService)

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(middleware.CORS())
	router.Use(gin.Recovery())
	health.Register(router, db)
	openapi.Register(router)
	routes.RegisterAuth(router, authHandler, authService)
	organizationRoutes.Register(router, orgHandler, authService)
	projectRoutes.Register(router, projectAPIHandler, authService, projectAuthorizer)
	taskRoutes.Register(router, taskAPIHandler, authService, projectAuthorizer)
	commentRoutes.Register(router, commentAPIHandler, authService, projectAuthorizer)
	attachmentRoutes.Register(router, attachmentAPIHandler, authService, projectAuthorizer)
	dashboardRoutes.Register(router, dashboardAPIHandler, authService)
	notificationRoutes.Register(router, notificationAPIHandler, authService)
	auditAPI.RegisterTenant(router, auditHandler, authService)
	auditAPI.RegisterPlatform(router, auditHandler, authService)
	platformAPI.Register(router, platformHandler, authService)

	address := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if address == "" {
		address = ":8080"
	}
	server := &http.Server{
		Addr:              address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP API: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
		if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server shutdown failed: %w", err)
		}
		return nil
	}
}
