package handler

import (
	"net/http"
	"time"

	"taskflow/internal/middleware"
	"taskflow/internal/model"
	"taskflow/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

type createTaskRequest struct {
	AssignedTo  *uuid.UUID         `json:"assigned_to"`
	Title       string             `json:"title" binding:"required"`
	Description *string            `json:"description"`
	Status      model.TaskStatus   `json:"status"`
	Priority    model.TaskPriority `json:"priority"`
	DueDate     *time.Time         `json:"due_date"`
}

type updateTaskRequest struct {
	AssignedTo  *uuid.UUID         `json:"assigned_to"`
	Title       string             `json:"title" binding:"required"`
	Description *string            `json:"description"`
	Status      model.TaskStatus   `json:"status"`
	Priority    model.TaskPriority `json:"priority"`
	DueDate     *time.Time         `json:"due_date"`
}

func (h *TaskHandler) Create(c *gin.Context) {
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

	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados da tarefa inválidos"})
		return
	}

	task, err := h.taskService.Create(c.Request.Context(), actorID, actorRole, &model.Task{
		ProjectID:   projectID,
		AssignedTo:  req.AssignedTo,
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, task)
}

func (h *TaskHandler) GetByID(c *gin.Context) {
	taskID, ok := parseUUIDParam(c, "taskId")
	if !ok {
		return
	}

	actorID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "utilizador não autenticado"})
		return
	}
	actorRole, _ := middleware.GetUserRole(c)

	task, err := h.taskService.GetByID(c.Request.Context(), actorID, actorRole, taskID)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) ListByProject(c *gin.Context) {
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

	ctx := c.Request.Context()
	if assigneeParam := c.Query("assigned_to"); assigneeParam != "" {
		userID, err := uuid.Parse(assigneeParam)
		if err != nil || userID == uuid.Nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "assigned_to inválido"})
			return
		}
		tasks, err := h.taskService.ListByProjectAndAssignee(ctx, actorID, actorRole, projectID, userID)
		if err != nil {
			writeServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, tasks)
		return
	}

	if statusParam := c.Query("status"); statusParam != "" {
		tasks, err := h.taskService.ListByProjectAndStatus(ctx, actorID, actorRole, projectID, model.TaskStatus(statusParam))
		if err != nil {
			writeServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, tasks)
		return
	}

	if priorityParam := c.Query("priority"); priorityParam != "" {
		tasks, err := h.taskService.ListByProjectAndPriority(ctx, actorID, actorRole, projectID, model.TaskPriority(priorityParam))
		if err != nil {
			writeServiceError(c, err)
			return
		}
		c.JSON(http.StatusOK, tasks)
		return
	}

	tasks, err := h.taskService.ListByProject(ctx, actorID, actorRole, projectID)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) ListByAssignee(c *gin.Context) {
	userID, ok := parseUUIDParam(c, "userId")
	if !ok {
		return
	}

	tasks, err := h.taskService.ListByAssignee(c.Request.Context(), userID)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) Update(c *gin.Context) {
	taskID, ok := parseUUIDParam(c, "taskId")
	if !ok {
		return
	}

	actorID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "utilizador não autenticado"})
		return
	}
	actorRole, _ := middleware.GetUserRole(c)

	var req updateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "dados da tarefa inválidos"})
		return
	}

	task, err := h.taskService.Update(
		c.Request.Context(),
		actorID,
		actorRole,
		taskID,
		req.AssignedTo,
		req.Title,
		req.Description,
		req.Status,
		req.Priority,
		req.DueDate,
	)
	if err != nil {
		writeServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	taskID, ok := parseUUIDParam(c, "taskId")
	if !ok {
		return
	}

	actorID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "utilizador não autenticado"})
		return
	}
	actorRole, _ := middleware.GetUserRole(c)

	if err := h.taskService.Delete(c.Request.Context(), actorID, actorRole, taskID); err != nil {
		writeServiceError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
