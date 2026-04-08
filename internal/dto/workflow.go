package dto

type CreateWorkflowRequest struct {
	Title       string `json:"title" validate:"required"`
	Description string `json:"description"`
}

type WorkflowResponse struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	UserID      int64  `json:"user_id"`
}
