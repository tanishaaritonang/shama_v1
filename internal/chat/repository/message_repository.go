package repository

import (
	"context"

	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/jmoiron/sqlx"
)

type MessageRepository interface {
	CreateMessage(ctx context.Context, message *entity.Message) (*entity.Message, error)
	ListMessagesByChannel(ctx context.Context, channel string) ([]entity.Message, error)
}

type messageRepository struct {
	db *sqlx.DB
}

func NewMessageRepository(db *sqlx.DB) MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) CreateMessage(ctx context.Context, message *entity.Message) (*entity.Message, error) {
	var createdMessage entity.Message
	query := `INSERT INTO messages (content, channel, user_id) VALUES ($1, $2, $3) RETURNING id, content, channel, user_id, created_at`
	
	err := r.db.QueryRowxContext(ctx, query, message.Content, message.Channel, message.UserID).Scan(
		&createdMessage.ID, &createdMessage.Content, &createdMessage.Channel,
		&createdMessage.UserID, &createdMessage.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &createdMessage, nil
}

func (r *messageRepository) ListMessagesByChannel(ctx context.Context, channel string) ([]entity.Message, error) {
	var messages []entity.Message
	query := `SELECT id, content, channel, user_id, created_at FROM messages WHERE channel = $1 ORDER BY created_at ASC`
	
	rows, err := r.db.QueryxContext(ctx, query, channel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var message entity.Message
		if err := rows.Scan(&message.ID, &message.Content, &message.Channel,
			&message.UserID, &message.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, message)
	}
	
	return messages, nil
}
