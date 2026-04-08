package dto

type MessageRequest struct {
	Content string `json:"content" validate:"required"`
	Channel string `json:"channel" validate:"required"`
}

type MessageResponse struct {
	ID      int64  `json:"id"`
	Content string `json:"content"`
	Channel string `json:"channel"`
	UserID  int64  `json:"user_id"`
	Name    string `json:"name"`
}
