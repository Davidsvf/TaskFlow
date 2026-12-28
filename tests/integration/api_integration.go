//go:build integration

package integration

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"taskflow/internal/handler"
	"taskflow/internal/repository"
	"taskflow/internal/routes"
	"taskflow/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func startTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = os.Getenv("DATABASE_URL")
	}
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL ou DATABASE_URL não definida")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		jwtSecret = "test-secret-key-with-at-least-32-bytes-123456"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("falha ao ligar ao PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping ao PostgreSQL falhou: %v", err)
	}

	gin.SetMode(gin.TestMode)

	userRepo := repository.NewUserRepository(pool)
	refreshRepo := repository.NewRefreshTokenRepository(pool)
	projectRepo := repository.NewProjectRepository(pool)
	memberRepo := repository.NewProjectMemberRepository(pool)
	taskRepo := repository.NewTaskRepository(pool)

	authSvc, err := service.NewAuthService(userRepo, refreshRepo, jwtSecret, 15*time.Minute, 24*time.Hour)
	if err != nil {
		t.Fatalf("falha ao criar AuthService: %v", err)
	}
	userSvc := service.NewUserService(userRepo)
	projectSvc := service.NewProjectService(projectRepo, memberRepo)
	memberSvc := service.NewProjectMemberService(memberRepo, projectRepo, userRepo)
	taskSvc := service.NewTaskService(taskRepo, memberRepo, projectRepo)

	router := routes.NewRouter(routes.RouterDeps{
		AuthService:    authSvc,
		AuthHandler:    handler.NewAuthHandler(authSvc),
		UserHandler:    handler.NewUserHandler(userSvc),
		ProjectHandler: handler.NewProjectHandler(projectSvc),
		MemberHandler:  handler.NewProjectMemberHandler(memberSvc),
		TaskHandler:    handler.NewTaskHandler(taskSvc),
	})

	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return srv
}

func TestIntegration_HealthEndpoint(t *testing.T) {
	srv := startTestServer(t)

	resp, err := srv.Client().Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("request /health falhou: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Fatalf("esperava 200 em /health, recebi %d", resp.StatusCode)
	}
}
