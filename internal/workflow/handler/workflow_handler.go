package handler

import (
	"strconv"

	"github.com/JordanMarcelino/go-gin-starter/internal/constant"
	"github.com/JordanMarcelino/go-gin-starter/internal/dto"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/utils/ginutils"
	"github.com/JordanMarcelino/go-gin-starter/internal/workflow/service"
	"github.com/gin-gonic/gin"
)

type WorkflowHandler struct {
	workflowService service.WorkflowService
}

func NewWorkflowHandler(workflowService service.WorkflowService) *WorkflowHandler {
	return &WorkflowHandler{
		workflowService: workflowService,
	}
}

func (h *WorkflowHandler) CreateWorkflow(ctx *gin.Context) {
	var req dto.CreateWorkflowRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(err)
		return
	}

	userID := h.getUserID(ctx)
	workflow, err := h.workflowService.CreateWorkflow(ctx.Request.Context(), userID, req)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseCreated(ctx, workflow)
}

func (h *WorkflowHandler) GetWorkflowByID(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}

	workflow, err := h.workflowService.GetWorkflowByID(ctx.Request.Context(), id)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseOK(ctx, workflow)
}

func (h *WorkflowHandler) ListWorkflows(ctx *gin.Context) {
	userID := h.getUserID(ctx)
	workflows, err := h.workflowService.ListWorkflows(ctx.Request.Context(), userID)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseOK(ctx, workflows)
}

func (h *WorkflowHandler) ApproveWorkflow(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}

	userID := h.getUserID(ctx)
	workflow, err := h.workflowService.ApproveWorkflow(ctx.Request.Context(), userID, id)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseOK(ctx, workflow)
}

func (h *WorkflowHandler) RejectWorkflow(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.Error(err)
		return
	}

	userID := h.getUserID(ctx)
	workflow, err := h.workflowService.RejectWorkflow(ctx.Request.Context(), userID, id)
	if err != nil {
		ctx.Error(err)
		return
	}

	ginutils.ResponseOK(ctx, workflow)
}

func (h *WorkflowHandler) getUserID(ctx *gin.Context) int64 {
	if id, exists := ctx.Get(constant.CTX_USER_ID); exists {
		if userID, ok := id.(int64); ok {
			return userID
		}
	}
	return 0
}
