package handler

import (
	"encoding/json"
	"net/http"

	"halumart/backend/internal/middleware"
	jwtpkg "halumart/backend/internal/pkg/jwt"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/service"
	"halumart/backend/internal/ws"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatHandler struct {
	svc       *service.ChatService
	hub       *ws.ChatHub
	db        *pgxpool.Pool
	jwtSecret string
	upgrader  websocket.Upgrader
}

func NewChatHandler(svc *service.ChatService, hub *ws.ChatHub, db *pgxpool.Pool, jwtSecret string) *ChatHandler {
	return &ChatHandler{
		svc:       svc,
		hub:       hub,
		db:        db,
		jwtSecret: jwtSecret,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (h *ChatHandler) HandleWS(w http.ResponseWriter, r *http.Request) {
	tokenStr := r.URL.Query().Get("token")
	if tokenStr == "" {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token WebSocket tidak ditemukan.", nil)
		return
	}

	claims, err := jwtpkg.ParseAccessToken(h.jwtSecret, tokenStr)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token tidak valid atau kedaluwarsa.", nil)
		return
	}

	var status string
	var tokenVersion int
	if err := h.db.QueryRow(r.Context(), `SELECT status, token_version FROM users WHERE id = $1`, claims.UserID).Scan(&status, &tokenVersion); err != nil {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Pengguna tidak ditemukan.", nil)
		return
	}
	if status != "active" || tokenVersion != claims.TokenVersion {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid.", nil)
		return
	}

	storeID, err := h.svc.GetMyStoreID(r.Context(), claims.UserID)
	if err != nil {
		response.FromError(w, err)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	h.hub.Register(storeID, conn)
}

func (h *ChatHandler) ListRooms(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	rooms, err := h.svc.ListRooms(r.Context(), userID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, rooms, nil)
}

func (h *ChatHandler) CreateOrGetRoom(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req struct {
		TargetStoreID string `json:"target_store_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	targetStoreID, err := uuid.Parse(req.TargetStoreID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID toko tujuan tidak valid.", nil)
		return
	}

	roomID, err := h.svc.CreateOrGetRoom(r.Context(), userID, targetStoreID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]uuid.UUID{"room_id": roomID}, nil)
}

func (h *ChatHandler) GetRoomMessages(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID ruang chat tidak valid.", nil)
		return
	}

	messages, err := h.svc.GetRoomMessages(r.Context(), userID, roomID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, messages, nil)
}

func (h *ChatHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	roomID, err := uuid.Parse(chi.URLParam(r, "roomId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID ruang chat tidak valid.", nil)
		return
	}

	var req struct {
		Content   string     `json:"content"`
		ProductID *uuid.UUID `json:"product_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}

	msg, err := h.svc.SendMessage(r.Context(), userID, roomID, req.Content, req.ProductID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, msg, nil)
}
