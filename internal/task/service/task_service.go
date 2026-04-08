package service

import (
	"context"

	"github.com/JordanMarcelino/go-gin-starter/internal/dto"
	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/httperror"
	"github.com/JordanMarcelino/go-gin-starter/internal/task/repository"
)

type TaskService interface {
	CreateTask(ctx context.Context, userID int64, req dto.CreateTaskRequest) (*entity.Task, error)
	GetTaskByID(ctx context.Context, id int64) (*entity.Task, error)
	ListTasks(ctx context.Context, userID int64) ([]entity.Task, error)
	UpdateTask(ctx context.Context, userID, id int64, req dto.UpdateTaskRequest) (*entity.Task, error)
}

type taskService struct {
	taskRepo repository.TaskRepository
}

func NewTaskService(taskRepo repository.TaskRepository) TaskService {
	return &taskService{
		taskRepo: taskRepo,
	}
}

func (s *taskService) CreateTask(ctx context.Context, userID int64, req dto.CreateTaskRequest) (*entity.Task, error) {
	task := &entity.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      entity.TaskStatusTODO,
		UserID:      userID,
	}

	if req.Status != "" {
		task.Status = req.Status
	}

	createdTask, err := s.taskRepo.CreateTask(ctx, task)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	return createdTask, nil
}

func (s *taskService) GetTaskByID(ctx context.Context, id int64) (*entity.Task, error) {
	task, err := s.taskRepo.GetTaskByID(ctx, id)
	if err != nil {
		return nil, httperror.NewServerError()
	}
	return task, nil
}

func (s *taskService) ListTasks(ctx context.Context, userID int64) ([]entity.Task, error) {
	tasks, err := s.taskRepo.ListTasks(ctx, userID)
	if err != nil {
		return nil, httperror.NewServerError()
	}
	return tasks, nil
}

func (s *taskService) UpdateTask(ctx context.Context, userID, id int64, req dto.UpdateTaskRequest) (*entity.Task, error) {
	// First get the task
	task, err := s.taskRepo.GetTaskByID(ctx, id)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	// Check if task belongs to user
	if task.UserID != userID {
		return nil, httperror.NewUnauthorizedError()
	}

	// Update task
	task.Title = req.Title
	task.Description = req.Description
	task.Status = req.Status

	updatedTask, err := s.taskRepo.UpdateTask(ctx, task)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	return updatedTask, nil
}
