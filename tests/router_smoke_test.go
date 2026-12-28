package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"taskflow/internal/middleware"
	"taskflow/internal/model"
	"taskflow/internal/routes"
	"taskflow/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type stubTokenParser struct {
	claims *service.AccessClaims
	err    error
}

func (s stubTokenParser) ParseAccessToken(_ string) (*service.AccessClaims, error) {
	return s.claims, s.err
}

func TestMiddleware_AuthAndRoleGuards(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(middleware.Recovery())

	parser := stubTokenParser{
		claims: &service.AccessClaims{
			UserID: uuid.New(),
			Role:   model.RoleMember,
		},
	}

	protected := engine.Group("/api/v1")
	protected.Use(middleware.AuthRequired(parser))
	protected.GET("/me", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	protected.DELETE("/admin-only", middleware.RequireRoles(model.RoleAdmin), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	// Sem header Authorization -> 401
	reqNoAuth := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	recNoAuth := httptest.NewRecorder()
	engine.ServeHTTP(recNoAuth, reqNoAuth)
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401 sem token, recebi %d", recNoAuth.Code)
	}

	// Com Bearer válido mas role member em rota admin -> 403
	reqForbidden := httptest.NewRequest(http.MethodDelete, "/api/v1/admin-only", nil)
	reqForbidden.Header.Set("Authorization", "Bearer dummy-token")
	recForbidden := httptest.NewRecorder()
	engine.ServeHTTP(recForbidden, reqForbidden)
	if recForbidden.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 para role member, recebi %d", recForbidden.Code)
	}

	// Rota permitida -> 200
	reqOK := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	reqOK.Header.Set("Authorization", "Bearer dummy-token")
	recOK := httptest.NewRecorder()
	engine.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("esperava 200 em /me, recebi %d", recOK.Code)
	}
}

func TestRouterDeps_ZeroValueDoesNotPanicOnHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := routes.NewRouter(routes.RouterDeps{})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 em /health, recebi %d", rec.Code)
	}
}
