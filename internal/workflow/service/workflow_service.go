package service

import (
	"context"

	"github.com/JordanMarcelino/go-gin-starter/internal/dto"
	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/httperror"
	"github.com/JordanMarcelino/go-gin-starter/internal/workflow/repository"
)

type WorkflowService interface {
	CreateWorkflow(ctx context.Context, userID int64, req dto.CreateWorkflowRequest) (*entity.Workflow, error)
	GetWorkflowByID(ctx context.Context, id int64) (*entity.Workflow, error)
	ListWorkflows(ctx context.Context, userID int64) ([]entity.Workflow, error)
	ApproveWorkflow(ctx context.Context, userID, id int64) (*entity.Workflow, error)
	RejectWorkflow(ctx context.Context, userID, id int64) (*entity.Workflow, error)
}

type workflowService struct {
	workflowRepo repository.WorkflowRepository
}

func NewWorkflowService(workflowRepo repository.WorkflowRepository) WorkflowService {
	return &workflowService{
		workflowRepo: workflowRepo,
	}
}

func (s *workflowService) CreateWorkflow(ctx context.Context, userID int64, req dto.CreateWorkflowRequest) (*entity.Workflow, error) {
	workflow := &entity.Workflow{
		Title:       req.Title,
		Description: req.Description,
		Status:      entity.WorkflowStatusPENDING,
		UserID:      userID,
	}

	createdWorkflow, err := s.workflowRepo.CreateWorkflow(ctx, workflow)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	return createdWorkflow, nil
}

func (s *workflowService) GetWorkflowByID(ctx context.Context, id int64) (*entity.Workflow, error) {
	workflow, err := s.workflowRepo.GetWorkflowByID(ctx, id)
	if err != nil {
		return nil, httperror.NewServerError()
	}
	return workflow, nil
}

func (s *workflowService) ListWorkflows(ctx context.Context, userID int64) ([]entity.Workflow, error) {
	workflows, err := s.workflowRepo.ListWorkflows(ctx, userID)
	if err != nil {
		return nil, httperror.NewServerError()
	}
	return workflows, nil
}

func (s *workflowService) ApproveWorkflow(ctx context.Context, userID, id int64) (*entity.Workflow, error) {
	// First get the workflow
	workflow, err := s.workflowRepo.GetWorkflowByID(ctx, id)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	// Check if workflow belongs to user
	if workflow.UserID != userID {
		return nil, httperror.NewUnauthorizedError()
	}

	// Update status
	updatedWorkflow, err := s.workflowRepo.UpdateWorkflowStatus(ctx, id, entity.WorkflowStatusAPPROVED)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	return updatedWorkflow, nil
}

func (s *workflowService) RejectWorkflow(ctx context.Context, userID, id int64) (*entity.Workflow, error) {
	// First get the workflow
	workflow, err := s.workflowRepo.GetWorkflowByID(ctx, id)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	// Check if workflow belongs to user
	if workflow.UserID != userID {
		return nil, httperror.NewUnauthorizedError()
	}

	// Update status
	updatedWorkflow, err := s.workflowRepo.UpdateWorkflowStatus(ctx, id, entity.WorkflowStatusREJECTED)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	return updatedWorkflow, nil
}
