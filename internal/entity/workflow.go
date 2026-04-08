package entity

import "time"

type Workflow struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	UserID      int64     `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

const (
	WorkflowStatusPENDING  = "PENDING"
	WorkflowStatusAPPROVED = "APPROVED"
	WorkflowStatusREJECTED = "REJECTED"
)
