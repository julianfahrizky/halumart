package repository

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type dbQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func checkIdempotency(ctx context.Context, tx pgx.Tx, userID uuid.UUID, endpoint, key, reqHash string) (*IdempotentResult, error) {
	var existingHash string
	var existingStatus int
	var existingBody json.RawMessage
	err := tx.QueryRow(ctx, `
		SELECT request_hash, response_status, response_body
		FROM idempotency_keys
		WHERE user_id = $1 AND endpoint = $2 AND idempotency_key = $3
	`, userID, endpoint, key).Scan(&existingHash, &existingStatus, &existingBody)
	if err == nil {
		if existingHash != reqHash {
			return nil, response.NewAppError(http.StatusConflict, "IDEMPOTENCY_CONFLICT", "Idempotency-Key sudah digunakan dengan payload berbeda.", nil)
		}
		return &IdempotentResult{Replayed: true, Status: existingStatus, Body: existingBody}, nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return nil, err
}

func saveIdempotency(ctx context.Context, tx pgx.Tx, userID uuid.UUID, endpoint, key, reqHash string, status int, data any) error {
	respJSON, _ := json.Marshal(map[string]any{
		"success": true,
		"data":    data,
		"meta":    nil,
		"error":   nil,
	})
	_, err := tx.Exec(ctx, `
		INSERT INTO idempotency_keys (user_id, endpoint, idempotency_key, request_hash, response_status, response_body, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW() + INTERVAL '24 hours')
	`, userID, endpoint, key, reqHash, status, respJSON)
	return err
}

func getShippingMethodsMap(ctx context.Context, q dbQuerier) map[string]domain.ShippingMethod {
	res := make(map[string]domain.ShippingMethod)
	var raw json.RawMessage
	if err := q.QueryRow(ctx, `SELECT value FROM settings WHERE key = 'shipping_methods'`).Scan(&raw); err != nil {
		return res
	}
	var methods []domain.ShippingMethod
	if err := json.Unmarshal(raw, &methods); err != nil {
		return res
	}
	for _, m := range methods {
		res[m.Code] = m
	}
	return res
}

func resolveTierPrice(ctx context.Context, q dbQuerier, productID uuid.UUID, qty int) (int64, error) {
	var price int64
	err := q.QueryRow(ctx, `
		SELECT price
		FROM price_tiers
		WHERE product_id = $1 AND min_qty <= $2 AND (max_qty IS NULL OR max_qty >= $2)
		ORDER BY min_qty DESC
		LIMIT 1
	`, productID, qty).Scan(&price)
	if err == nil {
		return price, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}
	// Fallback to lowest tier (e.g. when qty < MOQ in cart preview)
	err = q.QueryRow(ctx, `
		SELECT price FROM price_tiers WHERE product_id = $1 ORDER BY min_qty ASC LIMIT 1
	`, productID).Scan(&price)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return price, err
}

func createNotification(ctx context.Context, tx pgx.Tx, userID uuid.UUID, title, body, refType string, refID *uuid.UUID) {
	_, _ = tx.Exec(ctx, `
		INSERT INTO notifications (user_id, title, body, ref_type, ref_id)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, title, body, refType, refID)
}

func finalizeCompletedOrderMetrics(ctx context.Context, tx pgx.Tx, orderID, storeID uuid.UUID, total int64) error {
	if _, err := tx.Exec(ctx, `UPDATE stores SET virtual_revenue = virtual_revenue + $1, updated_at = NOW() WHERE id = $2`, total, storeID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE products p
		SET sold_count = p.sold_count + sub.total_qty, updated_at = NOW()
		FROM (SELECT product_id, SUM(qty) AS total_qty FROM order_items WHERE order_id = $1 GROUP BY product_id) sub
		WHERE p.id = sub.product_id
	`, orderID); err != nil {
		return err
	}
	return nil
}

func insertAuditLog(ctx context.Context, tx pgx.Tx, adminID uuid.UUID, action, entity, entityID string, beforeData, afterData any, reason, ip string) error {
	var beforeJSON, afterJSON []byte
	if beforeData != nil {
		beforeJSON, _ = json.Marshal(beforeData)
	}
	if afterData != nil {
		afterJSON, _ = json.Marshal(afterData)
	}
	var ipParam *string
	if strings.TrimSpace(ip) != "" {
		ipParam = &ip
	}
	var reasonParam *string
	if strings.TrimSpace(reason) != "" {
		reasonParam = &reason
	}
	var eidParam *string
	if strings.TrimSpace(entityID) != "" {
		eidParam = &entityID
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (admin_id, action, entity, entity_id, before_data, after_data, reason, ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::inet)
	`, adminID, action, entity, eidParam, beforeJSON, afterJSON, reasonParam, ipParam)
	return err
}

var nonAlnumRegex = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnumRegex.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "item"
	}
	return s
}
