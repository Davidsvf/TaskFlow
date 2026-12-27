package middleware

import (
	"net/http"

	"taskflow/internal/model"

	"github.com/gin-gonic/gin"
)

func RequireRoles(allowedRoles ...model.UserRole) gin.HandlerFunc {
	allowed := make(map[model.UserRole]struct{}, len(allowedRoles))
	for _, r := range allowedRoles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		role, ok := GetUserRole(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "utilizador não autenticado",
			})
			return
		}

		if _, permitted := allowed[role]; !permitted {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "sem permissão para aceder a este recurso",
			})
			return
		}

		c.Next()
	}
}
