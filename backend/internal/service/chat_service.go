package service

import (
	"context"
	"net/http"
	"strings"
	"time"

	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/repository"
	"halumart/backend/internal/ws"

	"github.com/google/uuid"
)

type ChatService struct {
	repo *repository.ChatRepository
	hub  *ws.ChatHub
}

func NewChatService(repo *repository.ChatRepository, hub *ws.ChatHub) *ChatService {
	return &ChatService{repo: repo, hub: hub}
}

func (s *ChatService) GetMyStoreID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	return s.repo.GetStoreIDByOwner(ctx, userID)
}

func (s *ChatService) ListRooms(ctx context.Context, userID uuid.UUID) ([]repository.SellerChatRoomItem, error) {
	myStoreID, err := s.repo.GetStoreIDByOwner(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListRooms(ctx, myStoreID)
}

func (s *ChatService) CreateOrGetRoom(ctx context.Context, userID, targetStoreID uuid.UUID) (uuid.UUID, error) {
	myStoreID, err := s.repo.GetStoreIDByOwner(ctx, userID)
	if err != nil {
		return uuid.Nil, err
	}
	return s.repo.CreateOrGetRoom(ctx, myStoreID, targetStoreID)
}

func (s *ChatService) GetRoomMessages(ctx context.Context, userID, roomID uuid.UUID) ([]repository.SellerChatMessage, error) {
	myStoreID, err := s.repo.GetStoreIDByOwner(ctx, userID)
	if err != nil {
		return nil, err
	}
	messages, partnerStoreID, markedRead, err := s.repo.GetRoomMessages(ctx, myStoreID, roomID)
	if err != nil {
		return nil, err
	}

	if markedRead && s.hub != nil {
		readPayload := map[string]any{
			"room_id":         roomID,
			"reader_store_id": myStoreID,
			"read_at":         time.Now().UTC(),
		}
		s.hub.Publish(ctx, partnerStoreID, "messages_read", readPayload)
		s.hub.Publish(ctx, myStoreID, "messages_read", readPayload)
	}
	return messages, nil
}

func (s *ChatService) SendMessage(ctx context.Context, userID, roomID uuid.UUID, content string, productID *uuid.UUID) (*repository.SellerChatMessage, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Isi pesan tidak boleh kosong.", nil)
	}
	if len(content) > 2000 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Isi pesan maksimal 2000 karakter.", nil)
	}

	myStoreID, err := s.repo.GetStoreIDByOwner(ctx, userID)
	if err != nil {
		return nil, err
	}

	msg, partnerStoreID, err := s.repo.SendMessage(ctx, myStoreID, roomID, content, productID)
	if err != nil {
		return nil, err
	}

	if s.hub != nil {
		s.hub.Publish(ctx, partnerStoreID, "new_message", msg)
		s.hub.Publish(ctx, myStoreID, "new_message", msg)
	}
	return msg, nil
}
