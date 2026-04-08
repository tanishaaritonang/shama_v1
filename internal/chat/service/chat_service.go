package service

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/JordanMarcelino/go-gin-starter/internal/chat/repository"
	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/gorilla/websocket"
)

type ChatService interface {
	HandleWebSocket(ctx context.Context, w http.ResponseWriter, r *http.Request, userID int64, userName string)
}

type chatService struct {
	hub        *Hub
	messageRepo repository.MessageRepository
	upgrader   websocket.Upgrader
}

func NewChatService(hub *Hub, messageRepo repository.MessageRepository) ChatService {
	return &chatService{
		hub:        hub,
		messageRepo: messageRepo,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (s *chatService) HandleWebSocket(ctx context.Context, w http.ResponseWriter, r *http.Request, userID int64, userName string) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &Client{
		hub:    s.hub,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: userID,
		name:   userName,
	}

	s.hub.register <- client

	// Get channel from query parameter
	channel := r.URL.Query().Get("channel")
	if channel == "" {
		channel = "general"
	}
	client.channel = channel

	go client.writePump()
	go client.readPump(s.messageRepo, ctx)
}

func (c *Client) readPump(messageRepo repository.MessageRepository, ctx context.Context) {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				return
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		msg.UserID = c.userID
		msg.Name = c.name
		msg.Channel = c.channel

		// Persist message to database
		entityMsg := &entity.Message{
			Content: msg.Content,
			Channel: msg.Channel,
			UserID:  msg.UserID,
		}
		_, _ = messageRepo.CreateMessage(ctx, entityMsg)

		c.hub.broadcast <- &msg
	}
}

func (c *Client) writePump() {
	defer func() {
		c.conn.Close()
	}()

	for {
		message, ok := <-c.send
		if !ok {
			c.conn.WriteMessage(websocket.CloseMessage, []byte{})
			return
		}

		w, err := c.conn.NextWriter(websocket.TextMessage)
		if err != nil {
			return
		}
		w.Write(message)

		if err := w.Close(); err != nil {
			return
		}
	}
}
