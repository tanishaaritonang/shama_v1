package entity

import "time"

type File struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	MimeType string    `json:"mime_type"`
	UserID   int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}
