package ws

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 45 * time.Second
	maxMessageSize = 4096
)

const channelPrefix = "seller_chat:store:"

type Event struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type Client struct {
	hub     *ChatHub
	storeID uuid.UUID
	conn    *websocket.Conn
	send    chan []byte
}

type ChatHub struct {
	rdb     *redis.Client
	logger  zerolog.Logger
	mu      sync.RWMutex
	clients map[uuid.UUID]map[*Client]bool
}

func NewChatHub(rdb *redis.Client, logger zerolog.Logger) *ChatHub {
	return &ChatHub{
		rdb:     rdb,
		logger:  logger,
		clients: make(map[uuid.UUID]map[*Client]bool),
	}
}

func (h *ChatHub) Register(storeID uuid.UUID, conn *websocket.Conn) {
	client := &Client{
		hub:     h,
		storeID: storeID,
		conn:    conn,
		send:    make(chan []byte, 64),
	}

	h.mu.Lock()
	if h.clients[storeID] == nil {
		h.clients[storeID] = make(map[*Client]bool)
	}
	h.clients[storeID][client] = true
	h.mu.Unlock()

	go client.writePump()
	go client.readPump()
}

func (h *ChatHub) unregister(client *Client) {
	h.mu.Lock()
	if group, ok := h.clients[client.storeID]; ok {
		if _, exists := group[client]; exists {
			delete(group, client)
			close(client.send)
		}
		if len(group) == 0 {
			delete(h.clients, client.storeID)
		}
	}
	h.mu.Unlock()
}

func (h *ChatHub) Publish(ctx context.Context, targetStoreID uuid.UUID, eventType string, payload any) {
	data, err := json.Marshal(Event{
		Type:    eventType,
		Payload: payload,
	})
	if err != nil {
		h.logger.Error().Err(err).Str("event", eventType).Msg("failed to marshal chat ws event")
		return
	}

	if h.rdb != nil {
		channel := channelPrefix + targetStoreID.String()
		if err := h.rdb.Publish(ctx, channel, data).Err(); err != nil {
			h.logger.Warn().Err(err).Str("channel", channel).Msg("redis publish failed, falling back to local broadcast")
			h.broadcastLocal(targetStoreID, data)
		}
		return
	}

	h.broadcastLocal(targetStoreID, data)
}

func (h *ChatHub) SubscribeRedis(ctx context.Context) {
	if h.rdb == nil {
		return
	}

	for {
		if ctx.Err() != nil {
			return
		}

		pubsub := h.rdb.PSubscribe(ctx, channelPrefix+"*")
		if _, err := pubsub.Receive(ctx); err != nil {
			h.logger.Warn().Err(err).Msg("redis chat pubsub subscribe error, retrying in 3s")
			_ = pubsub.Close()
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
				continue
			}
		}

		h.logger.Info().Msg("subscribed to redis seller chat pubsub")
		ch := pubsub.Channel()
	loop:
		for {
			select {
			case <-ctx.Done():
				_ = pubsub.Close()
				return
			case msg, ok := <-ch:
				if !ok {
					break loop
				}
				rawStoreID := strings.TrimPrefix(msg.Channel, channelPrefix)
				storeID, err := uuid.Parse(rawStoreID)
				if err != nil {
					continue
				}
				h.broadcastLocal(storeID, []byte(msg.Payload))
			}
		}
		_ = pubsub.Close()
	}
}

func (h *ChatHub) broadcastLocal(storeID uuid.UUID, data []byte) {
	h.mu.RLock()
	group := h.clients[storeID]
	targets := make([]*Client, 0, len(group))
	for c := range group {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.send <- data:
		default:
			h.unregister(c)
			_ = c.conn.Close()
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister(c)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
