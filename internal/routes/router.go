package routes

import (
	"net/http"

	"taskflow/internal/handler"
	"taskflow/internal/middleware"
	"taskflow/internal/model"
	"taskflow/internal/service"

	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	AuthService    *service.AuthService
	AuthHandler    *handler.AuthHandler
	UserHandler    *handler.UserHandler
	ProjectHandler *handler.ProjectHandler
	MemberHandler  *handler.ProjectMemberHandler
	TaskHandler    *handler.TaskHandler
}

func NewRouter(deps RouterDeps) *gin.Engine {
	r := gin.New()
	r.Use(middleware.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")

	// Rotas públicas
	auth := v1.Group("/auth")
	{
		auth.POST("/register", deps.UserHandler.Register)
		auth.POST("/login", deps.AuthHandler.Login)
		auth.POST("/refresh", deps.AuthHandler.Refresh)
		auth.POST("/logout", deps.AuthHandler.Logout)
	}

	// Rotas protegidas por JWT
	protected := v1.Group("")
	protected.Use(middleware.AuthRequired(deps.AuthService))

	// Utilizadores
	users := protected.Group("/users")
	{
		users.GET("", middleware.RequireRoles(model.RoleAdmin, model.RoleManager), deps.UserHandler.ListAllActive)
		users.GET("/:id", deps.UserHandler.GetByID)
		users.PUT("/:id", deps.UserHandler.Update)
		users.DELETE("/:id", middleware.RequireRoles(model.RoleAdmin), deps.UserHandler.Deactivate)
		users.GET("/:userId/projects", deps.MemberHandler.ListByMember)
		users.GET("/:userId/tasks", deps.TaskHandler.ListByAssignee)
	}

	// Projetos
	projects := protected.Group("/projects")
	{
		projects.POST("", deps.ProjectHandler.Create)
		projects.GET("/by-status", deps.ProjectHandler.ListByStatus)
		projects.GET("/owner/:ownerId", deps.ProjectHandler.ListByOwner)
		projects.GET("/:id", deps.ProjectHandler.GetByID)
		projects.PUT("/:id", deps.ProjectHandler.Update)
		projects.POST("/:id/archive", deps.ProjectHandler.Archive)
		projects.POST("/:id/activate", deps.ProjectHandler.Activate)

		// Membros do projeto
		projects.GET("/:id/members", deps.MemberHandler.ListByProject)
		projects.POST("/:id/members", deps.MemberHandler.Add)
		projects.PATCH("/:id/members/:userId/role", deps.MemberHandler.UpdateRole)
		projects.DELETE("/:id/members/:userId", deps.MemberHandler.Remove)

		// Tarefas do projeto
		projects.GET("/:id/tasks", deps.TaskHandler.ListByProject)
		projects.POST("/:id/tasks", deps.TaskHandler.Create)
	}

	// Tarefas por ID
	tasks := protected.Group("/tasks")
	{
		tasks.GET("/:taskId", deps.TaskHandler.GetByID)
		tasks.PUT("/:taskId", deps.TaskHandler.Update)
		tasks.DELETE("/:taskId", deps.TaskHandler.Delete)
	}

	return r
}
