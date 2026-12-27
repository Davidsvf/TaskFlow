package handler

import (
	"net/http"

	"taskflow/internal/middleware"
	"taskflow/internal/model"
	"taskflow/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProjectMemberHandler struct {
	memberService *service.ProjectMemberService
}

func NewProjectMemberHandler(memberService *service.ProjectMemberService) *ProjectMemberHandler {
	return &ProjectMemberHandler{memberService: memberService}
}

type addMemberRequest struct {
	UserID uuid.UUID         `json:"user_id" binding:"required"`
	Role   model.ProjectRole `json:"role" binding:"required"`
}

type updateMemberRoleRequest struct {
	Role model.ProjectRole `json:"role" binding:"required"`
}

func (h *ProjectMemberHandler) Add(c *gin.Context) {
	projectID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	actorID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "utilizador não autenticado"})
		return
	}
	actorRole, _ := middleware.GetUserRole(c)

	var req addMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados de membro inválidos"})
		return
	}

	member, err := h.memberService.Add(c.Request.Context(), actorID, actorRole, projectID, req.UserID, req.Role)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, member)
}

func (h *ProjectMemberHandler) ListByProject(c *gin.Context) {
	projectID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	actorID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "utilizador não autenticado"})
		return
	}
	actorRole, _ := middleware.GetUserRole(c)

	members, err := h.memberService.ListByProject(c.Request.Context(), actorID, actorRole, projectID)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, members)
}

func (h *ProjectMemberHandler) ListByMember(c *gin.Context) {
	userID, ok := parseUUIDParam(c, "userId")
	if !ok {
		return
	}

	members, err := h.memberService.ListByMember(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, members)
}

func (h *ProjectMemberHandler) UpdateRole(c *gin.Context) {
	projectID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	userID, ok := parseUUIDParam(c, "userId")
	if !ok {
		return
	}

	actorID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "utilizador não autenticado"})
		return
	}
	actorRole, _ := middleware.GetUserRole(c)

	var req updateMemberRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "role inválida"})
		return
	}

	member, err := h.memberService.UpdateRole(c.Request.Context(), actorID, actorRole, projectID, userID, req.Role)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, member)
}

func (h *ProjectMemberHandler) Remove(c *gin.Context) {
	projectID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}
	userID, ok := parseUUIDParam(c, "userId")
	if !ok {
		return
	}

	actorID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "utilizador não autenticado"})
		return
	}
	actorRole, _ := middleware.GetUserRole(c)

	if err := h.memberService.Remove(c.Request.Context(), actorID, actorRole, projectID, userID); err != nil {
		writeServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
