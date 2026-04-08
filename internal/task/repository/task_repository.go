package repository

import (
	"context"

	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/jmoiron/sqlx"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, task *entity.Task) (*entity.Task, error)
	GetTaskByID(ctx context.Context, id int64) (*entity.Task, error)
	ListTasks(ctx context.Context, userID int64) ([]entity.Task, error)
	UpdateTask(ctx context.Context, task *entity.Task) (*entity.Task, error)
}

type taskRepository struct {
	db *sqlx.DB
}

func NewTaskRepository(db *sqlx.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) CreateTask(ctx context.Context, task *entity.Task) (*entity.Task, error) {
	var createdTask entity.Task
	query := `INSERT INTO tasks (title, description, status, user_id) VALUES ($1, $2, $3, $4) RETURNING id, title, description, status, user_id, created_at, updated_at`
	
	err := r.db.QueryRowxContext(ctx, query, task.Title, task.Description, task.Status, task.UserID).Scan(
		&createdTask.ID, &createdTask.Title, &createdTask.Description, &createdTask.Status,
		&createdTask.UserID, &createdTask.CreatedAt, &createdTask.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &createdTask, nil
}

func (r *taskRepository) GetTaskByID(ctx context.Context, id int64) (*entity.Task, error) {
	var task entity.Task
	query := `SELECT id, title, description, status, user_id, created_at, updated_at FROM tasks WHERE id = $1 LIMIT 1`
	
	err := r.db.QueryRowxContext(ctx, query, id).Scan(
		&task.ID, &task.Title, &task.Description, &task.Status,
		&task.UserID, &task.CreatedAt, &task.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &task, nil
}

func (r *taskRepository) ListTasks(ctx context.Context, userID int64) ([]entity.Task, error) {
	var tasks []entity.Task
	query := `SELECT id, title, description, status, user_id, created_at, updated_at FROM tasks WHERE user_id = $1 ORDER BY created_at DESC`
	
	rows, err := r.db.QueryxContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var task entity.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Status,
			&task.UserID, &task.CreatedAt, &task.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	
	return tasks, nil
}

func (r *taskRepository) UpdateTask(ctx context.Context, task *entity.Task) (*entity.Task, error) {
	var updatedTask entity.Task
	query := `UPDATE tasks SET title = $2, description = $3, status = $4, updated_at = CURRENT_TIMESTAMP WHERE id = $1 RETURNING id, title, description, status, user_id, created_at, updated_at`
	
	err := r.db.QueryRowxContext(ctx, query, task.ID, task.Title, task.Description, task.Status).Scan(
		&updatedTask.ID, &updatedTask.Title, &updatedTask.Description, &updatedTask.Status,
		&updatedTask.UserID, &updatedTask.CreatedAt, &updatedTask.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &updatedTask, nil
}
