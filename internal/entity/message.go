package entity

import "time"

type Message struct {
	ID        int64     `json:"id"`
	Content   string    `json:"content"`
	Channel   string    `json:"channel"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}
