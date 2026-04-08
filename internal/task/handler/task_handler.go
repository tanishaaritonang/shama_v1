package handler

import (
	"strconv"

	"github.com/JordanMarcelino/go-gin-starter/internal/constant"
	"github.com/JordanMarcelino/go-gin-starter/internal/dto"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/utils/ginutils"
	"github.com/JordanMarcelino/go-gin-starter/internal/task/service"
	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	taskService service.TaskService
}

func NewTaskHandler(taskService service.TaskService) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
	}
}

func (h *TaskHandler) CreateTask(ctx *gin.Context) {
	var req dto.CreateTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(err)
		return
	}

	userID := h.getUserID(ctx)
	task, err := h.taskService.CreateTask(ctx.Request.Context(), userID, req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseCreated(ctx, task)
}

func (h *TaskHandler) GetTaskByID(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}

	task, err := h.taskService.GetTaskByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseOK(ctx, task)
}

func (h *TaskHandler) ListTasks(ctx *gin.Context) {
	userID := h.getUserID(ctx)
	tasks, err := h.taskService.ListTasks(ctx.Request.Context(), userID)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseOK(ctx, tasks)
}

func (h *TaskHandler) UpdateTask(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}

	var req dto.UpdateTaskRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(err)
		return
	}

	userID := h.getUserID(ctx)
	task, err := h.taskService.UpdateTask(ctx.Request.Context(), userID, id, req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseOK(ctx, task)
}

func (h *TaskHandler) getUserID(ctx *gin.Context) int64 {
	if id, exists := ctx.Get(constant.CTX_USER_ID); exists {
		if userID, ok := id.(int64); ok {
			return userID
		}
	}
	return 0
}
