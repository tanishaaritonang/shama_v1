package repository

import (
	"context"

	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/jmoiron/sqlx"
)

type WorkflowRepository interface {
	CreateWorkflow(ctx context.Context, workflow *entity.Workflow) (*entity.Workflow, error)
	GetWorkflowByID(ctx context.Context, id int64) (*entity.Workflow, error)
	ListWorkflows(ctx context.Context, userID int64) ([]entity.Workflow, error)
	UpdateWorkflowStatus(ctx context.Context, id int64, status string) (*entity.Workflow, error)
}

type workflowRepository struct {
	db *sqlx.DB
}

func NewWorkflowRepository(db *sqlx.DB) WorkflowRepository {
	return &workflowRepository{db: db}
}

func (r *workflowRepository) CreateWorkflow(ctx context.Context, workflow *entity.Workflow) (*entity.Workflow, error) {
	var createdWorkflow entity.Workflow
	query := `INSERT INTO workflows (title, description, status, user_id) VALUES ($1, $2, $3, $4) RETURNING id, title, description, status, user_id, created_at, updated_at`
	
	err := r.db.QueryRowxContext(ctx, query, workflow.Title, workflow.Description, workflow.Status, workflow.UserID).Scan(
		&createdWorkflow.ID, &createdWorkflow.Title, &createdWorkflow.Description, &createdWorkflow.Status,
		&createdWorkflow.UserID, &createdWorkflow.CreatedAt, &createdWorkflow.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &createdWorkflow, nil
}

func (r *workflowRepository) GetWorkflowByID(ctx context.Context, id int64) (*entity.Workflow, error) {
	var workflow entity.Workflow
	query := `SELECT id, title, description, status, user_id, created_at, updated_at FROM workflows WHERE id = $1 LIMIT 1`
	
	err := r.db.QueryRowxContext(ctx, query, id).Scan(
		&workflow.ID, &workflow.Title, &workflow.Description, &workflow.Status,
		&workflow.UserID, &workflow.CreatedAt, &workflow.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &workflow, nil
}

func (r *workflowRepository) ListWorkflows(ctx context.Context, userID int64) ([]entity.Workflow, error) {
	var workflows []entity.Workflow
	query := `SELECT id, title, description, status, user_id, created_at, updated_at FROM workflows WHERE user_id = $1 ORDER BY created_at DESC`
	
	rows, err := r.db.QueryxContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var workflow entity.Workflow
		if err := rows.Scan(&workflow.ID, &workflow.Title, &workflow.Description, &workflow.Status,
			&workflow.UserID, &workflow.CreatedAt, &workflow.UpdatedAt); err != nil {
			return nil, err
		}
		workflows = append(workflows, workflow)
	}
	
	return workflows, nil
}

func (r *workflowRepository) UpdateWorkflowStatus(ctx context.Context, id int64, status string) (*entity.Workflow, error) {
	var workflow entity.Workflow
	query := `UPDATE workflows SET status = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $1 RETURNING id, title, description, status, user_id, created_at, updated_at`
	
	err := r.db.QueryRowxContext(ctx, query, id, status).Scan(
		&workflow.ID, &workflow.Title, &workflow.Description, &workflow.Status,
		&workflow.UserID, &workflow.CreatedAt, &workflow.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &workflow, nil
}
