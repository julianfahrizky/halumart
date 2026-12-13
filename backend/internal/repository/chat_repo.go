package repository

import (
	"context"
	"errors"
	"net/http"
	"time"

	"halumart/backend/internal/pkg/response"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepository struct {
	db *pgxpool.Pool
}

func NewChatRepository(db *pgxpool.Pool) *ChatRepository {
	return &ChatRepository{db: db}
}

type ChatProductSnippet struct {
	ID        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug"`
	Price     int64     `json:"price"`
	Thumbnail *string   `json:"thumbnail"`
}

type SellerChatRoomItem struct {
	ID               uuid.UUID `json:"id"`
	PartnerStoreID   uuid.UUID `json:"partner_store_id"`
	PartnerStoreName string    `json:"partner_store_name"`
	PartnerStoreSlug string    `json:"partner_store_slug"`
	PartnerStoreCity string    `json:"partner_store_city"`
	PartnerStoreLogo *string   `json:"partner_store_logo"`
	LastMessage      string    `json:"last_message"`
	LastMessageAt    time.Time `json:"last_message_at"`
	UnreadCount      int       `json:"unread_count"`
}

type SellerChatMessage struct {
	ID            uuid.UUID           `json:"id"`
	RoomID        uuid.UUID           `json:"room_id"`
	SenderStoreID uuid.UUID           `json:"sender_store_id"`
	ProductID     *uuid.UUID          `json:"product_id,omitempty"`
	Product       *ChatProductSnippet `json:"product,omitempty"`
	Content       string              `json:"content"`
	ReadAt        *time.Time          `json:"read_at"`
	CreatedAt     time.Time           `json:"created_at"`
}

func (r *ChatRepository) GetStoreIDByOwner(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	var storeID uuid.UUID
	err := r.db.QueryRow(ctx, `SELECT id FROM stores WHERE owner_id = $1`, userID).Scan(&storeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, response.NewAppError(http.StatusForbidden, "STORE_REQUIRED", "Anda harus memiliki toko terlebih dahulu untuk menggunakan fitur Chat Penjual.", nil)
	}
	if err != nil {
		return uuid.Nil, err
	}
	return storeID, nil
}

func (r *ChatRepository) ListRooms(ctx context.Context, myStoreID uuid.UUID) ([]SellerChatRoomItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			rm.id,
			partner.id,
			partner.name,
			partner.slug,
			partner.city,
			partner.logo_url,
			COALESCE(last_msg.content, ''),
			rm.last_message_at,
			COALESCE((
				SELECT COUNT(*)
				FROM seller_chat_messages m
				WHERE m.room_id = rm.id
				  AND m.sender_store_id <> $1
				  AND m.read_at IS NULL
			), 0) AS unread_count
		FROM seller_chat_rooms rm
		JOIN stores partner
		  ON partner.id = CASE WHEN rm.store_a_id = $1 THEN rm.store_b_id ELSE rm.store_a_id END
		LEFT JOIN LATERAL (
			SELECT content
			FROM seller_chat_messages
			WHERE room_id = rm.id
			ORDER BY created_at DESC
			LIMIT 1
		) last_msg ON TRUE
		WHERE rm.store_a_id = $1 OR rm.store_b_id = $1
		ORDER BY rm.last_message_at DESC
	`, myStoreID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]SellerChatRoomItem, 0)
	for rows.Next() {
		var item SellerChatRoomItem
		if err := rows.Scan(
			&item.ID,
			&item.PartnerStoreID,
			&item.PartnerStoreName,
			&item.PartnerStoreSlug,
			&item.PartnerStoreCity,
			&item.PartnerStoreLogo,
			&item.LastMessage,
			&item.LastMessageAt,
			&item.UnreadCount,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *ChatRepository) CreateOrGetRoom(ctx context.Context, myStoreID, targetStoreID uuid.UUID) (uuid.UUID, error) {
	if myStoreID == targetStoreID {
		return uuid.Nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Tidak dapat mengirim pesan ke toko sendiri.", nil)
	}

	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM stores WHERE id = $1)`, targetStoreID).Scan(&exists); err != nil {
		return uuid.Nil, err
	}
	if !exists {
		return uuid.Nil, response.NewAppError(http.StatusNotFound, "STORE_NOT_FOUND", "Toko tujuan tidak ditemukan.", nil)
	}

	storeA, storeB := myStoreID, targetStoreID
	if storeA.String() > storeB.String() {
		storeA, storeB = storeB, storeA
	}

	var roomID uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO seller_chat_rooms (store_a_id, store_b_id)
		VALUES ($1, $2)
		ON CONFLICT (store_a_id, store_b_id)
		DO UPDATE SET last_message_at = seller_chat_rooms.last_message_at
		RETURNING id
	`, storeA, storeB).Scan(&roomID)
	if err != nil {
		return uuid.Nil, err
	}
	return roomID, nil
}

func (r *ChatRepository) verifyRoomMembership(ctx context.Context, roomID, myStoreID uuid.UUID) (uuid.UUID, error) {
	var storeA, storeB uuid.UUID
	err := r.db.QueryRow(ctx, `SELECT store_a_id, store_b_id FROM seller_chat_rooms WHERE id = $1`, roomID).Scan(&storeA, &storeB)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, response.NewAppError(http.StatusNotFound, "ROOM_NOT_FOUND", "Ruang percakapan tidak ditemukan.", nil)
	}
	if err != nil {
		return uuid.Nil, err
	}
	if storeA == myStoreID {
		return storeB, nil
	}
	if storeB == myStoreID {
		return storeA, nil
	}
	return uuid.Nil, response.NewAppError(http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki akses ke ruang percakapan ini.", nil)
}

func (r *ChatRepository) GetRoomMessages(ctx context.Context, myStoreID, roomID uuid.UUID) ([]SellerChatMessage, uuid.UUID, bool, error) {
	partnerStoreID, err := r.verifyRoomMembership(ctx, roomID, myStoreID)
	if err != nil {
		return nil, uuid.Nil, false, err
	}

	tag, err := r.db.Exec(ctx, `
		UPDATE seller_chat_messages
		SET read_at = NOW()
		WHERE room_id = $1
		  AND sender_store_id <> $2
		  AND read_at IS NULL
	`, roomID, myStoreID)
	if err != nil {
		return nil, uuid.Nil, false, err
	}
	markedRead := tag.RowsAffected() > 0

	rows, err := r.db.Query(ctx, `
		SELECT
			m.id,
			m.room_id,
			m.sender_store_id,
			m.product_id,
			m.content,
			m.read_at,
			m.created_at,
			p.title,
			p.slug,
			COALESCE((SELECT MIN(pt.price) FROM price_tiers pt WHERE pt.product_id = p.id), 0) AS min_price,
			(SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order ASC LIMIT 1) AS thumb
		FROM seller_chat_messages m
		LEFT JOIN products p ON p.id = m.product_id
		WHERE m.room_id = $1
		ORDER BY m.created_at ASC
	`, roomID)
	if err != nil {
		return nil, uuid.Nil, false, err
	}
	defer rows.Close()

	messages := make([]SellerChatMessage, 0)
	for rows.Next() {
		var msg SellerChatMessage
		var pTitle, pSlug, pThumb *string
		var pPrice int64
		if err := rows.Scan(
			&msg.ID,
			&msg.RoomID,
			&msg.SenderStoreID,
			&msg.ProductID,
			&msg.Content,
			&msg.ReadAt,
			&msg.CreatedAt,
			&pTitle,
			&pSlug,
			&pPrice,
			&pThumb,
		); err != nil {
			return nil, uuid.Nil, false, err
		}
		if msg.ProductID != nil && pTitle != nil && pSlug != nil {
			msg.Product = &ChatProductSnippet{
				ID:        *msg.ProductID,
				Title:     *pTitle,
				Slug:      *pSlug,
				Price:     pPrice,
				Thumbnail: pThumb,
			}
		}
		messages = append(messages, msg)
	}
	return messages, partnerStoreID, markedRead, rows.Err()
}

func (r *ChatRepository) SendMessage(ctx context.Context, myStoreID, roomID uuid.UUID, content string, productID *uuid.UUID) (*SellerChatMessage, uuid.UUID, error) {
	partnerStoreID, err := r.verifyRoomMembership(ctx, roomID, myStoreID)
	if err != nil {
		return nil, uuid.Nil, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	var msg SellerChatMessage
	err = tx.QueryRow(ctx, `
		INSERT INTO seller_chat_messages (room_id, sender_store_id, product_id, content)
		VALUES ($1, $2, $3, $4)
		RETURNING id, room_id, sender_store_id, product_id, content, read_at, created_at
	`, roomID, myStoreID, productID, content).Scan(
		&msg.ID,
		&msg.RoomID,
		&msg.SenderStoreID,
		&msg.ProductID,
		&msg.Content,
		&msg.ReadAt,
		&msg.CreatedAt,
	)
	if err != nil {
		return nil, uuid.Nil, err
	}

	if _, err := tx.Exec(ctx, `UPDATE seller_chat_rooms SET last_message_at = $1 WHERE id = $2`, msg.CreatedAt, roomID); err != nil {
		return nil, uuid.Nil, err
	}

	if msg.ProductID != nil {
		var p ChatProductSnippet
		err := tx.QueryRow(ctx, `
			SELECT
				p.id,
				p.title,
				p.slug,
				COALESCE((SELECT MIN(pt.price) FROM price_tiers pt WHERE pt.product_id = p.id), 0),
				(SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order ASC LIMIT 1)
			FROM products p
			WHERE p.id = $1
		`, *msg.ProductID).Scan(&p.ID, &p.Title, &p.Slug, &p.Price, &p.Thumbnail)
		if err == nil {
			msg.Product = &p
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, uuid.Nil, err
	}
	return &msg, partnerStoreID, nil
}
