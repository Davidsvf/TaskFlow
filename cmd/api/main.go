package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"taskflow/internal/handler"
	"taskflow/internal/repository"
	"taskflow/internal/routes"
	"taskflow/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type config struct {
	Addr            string
	DatabaseURL     string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

func loadConfig() config {
	return config{
		Addr:            getEnv("SERVER_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		AccessTokenTTL:  getDurationEnv("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL: getDurationEnv("REFRESH_TOKEN_TTL", 7*24*time.Hour),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	if d, err := time.ParseDuration(raw); err == nil && d > 0 {
		return d
	}
	if mins, err := strconv.Atoi(raw); err == nil && mins > 0 {
		return time.Duration(mins) * time.Minute
	}
	return fallback
}

func main() {
	cfg := loadConfig()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL é obrigatória")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("erro ao ler DATABASE_URL: %v", err)
	}

	dbPool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.Fatalf("erro ao criar pool PostgreSQL: %v", err)
	}
	defer dbPool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
	defer cancelPing()
	if err := dbPool.Ping(pingCtx); err != nil {
		log.Fatalf("erro ao ligar ao PostgreSQL: %v", err)
	}

	// 1. Repositórios
	userRepo := repository.NewUserRepository(dbPool)
	refreshTokenRepo := repository.NewRefreshTokenRepository(dbPool)
	projectRepo := repository.NewProjectRepository(dbPool)
	memberRepo := repository.NewProjectMemberRepository(dbPool)
	taskRepo := repository.NewTaskRepository(dbPool)

	// 2. Serviços
	authService, err := service.NewAuthService(
		userRepo,
		refreshTokenRepo,
		cfg.JWTSecret,
		cfg.AccessTokenTTL,
		cfg.RefreshTokenTTL,
	)
	if err != nil {
		log.Fatalf("erro ao inicializar AuthService: %v", err)
	}

	userService := service.NewUserService(userRepo)
	projectService := service.NewProjectService(projectRepo, memberRepo)
	memberService := service.NewProjectMemberService(memberRepo, projectRepo, userRepo)
	taskService := service.NewTaskService(taskRepo, memberRepo, projectRepo)

	// 3. Handlers
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	projectHandler := handler.NewProjectHandler(projectService)
	memberHandler := handler.NewProjectMemberHandler(memberService)
	taskHandler := handler.NewTaskHandler(taskService)

	// 4. Router
	router := routes.NewRouter(routes.RouterDeps{
		AuthService:    authService,
		AuthHandler:    authHandler,
		UserHandler:    userHandler,
		ProjectHandler: projectHandler,
		MemberHandler:  memberHandler,
		TaskHandler:    taskHandler,
	})

	// 5. Servidor HTTP com graceful shutdown
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("TaskFlow API a correr em %s", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("erro no servidor HTTP: %v", err)
		}
	case <-ctx.Done():
		log.Println("a encerrar servidor...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("erro no shutdown gracioso: %v", err)
		}
	}
}
