package repository

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) ListBuyerOrders(ctx context.Context, userID uuid.UUID, status string, page, perPage int) ([]domain.Order, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM orders WHERE user_id = $1 AND ($2 = '' OR status = $2)
	`, userID, status).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.order_no, o.checkout_group_id, o.user_id, o.store_id, s.name, s.slug,
		       o.status, o.subtotal, o.discount, o.shipping_cost, o.total,
		       o.address_snapshot, o.shipping_method_snapshot, o.cancelled_reason, o.completed_at, o.created_at, o.updated_at
		FROM orders o
		JOIN stores s ON s.id = o.store_id
		WHERE o.user_id = $1 AND ($2 = '' OR o.status = $2)
		ORDER BY o.created_at DESC
		LIMIT $3 OFFSET $4
	`, userID, status, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]domain.Order, 0)
	for rows.Next() {
		var o domain.Order
		if err := rows.Scan(
			&o.ID, &o.OrderNo, &o.CheckoutGroupID, &o.UserID, &o.StoreID, &o.StoreName, &o.StoreSlug,
			&o.Status, &o.Subtotal, &o.Discount, &o.ShippingCost, &o.Total,
			&o.AddressSnapshot, &o.ShippingMethodSnapshot, &o.CancelledReason, &o.CompletedAt, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, o)
	}
	return list, total, rows.Err()
}

func (r *OrderRepository) GetOrderDetail(ctx context.Context, orderID uuid.UUID, actorUserID uuid.UUID, isAdmin bool) (*domain.OrderDetail, error) {
	var o domain.Order
	var storeOwnerID uuid.UUID
	err := r.db.QueryRow(ctx, `
		SELECT o.id, o.order_no, o.checkout_group_id, o.user_id, u.name, o.store_id, s.name, s.slug, s.owner_id,
		       o.status, o.subtotal, o.discount, o.shipping_cost, o.total,
		       o.address_snapshot, o.shipping_method_snapshot, o.cancelled_reason, o.completed_at, o.created_at, o.updated_at
		FROM orders o
		JOIN users u ON u.id = o.user_id
		JOIN stores s ON s.id = o.store_id
		WHERE o.id = $1
	`, orderID).Scan(
		&o.ID, &o.OrderNo, &o.CheckoutGroupID, &o.UserID, &o.BuyerName, &o.StoreID, &o.StoreName, &o.StoreSlug, &storeOwnerID,
		&o.Status, &o.Subtotal, &o.Discount, &o.ShippingCost, &o.Total,
		&o.AddressSnapshot, &o.ShippingMethodSnapshot, &o.CancelledReason, &o.CompletedAt, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}

	if !isAdmin && o.UserID != actorUserID && storeOwnerID != actorUserID {
		return nil, response.NewAppError(http.StatusForbidden, "FORBIDDEN", "Anda tidak berhak melihat pesanan ini.", nil)
	}

	itemRows, err := r.db.Query(ctx, `
		SELECT oi.id, oi.order_id, oi.product_id, p.slug, oi.variant_id,
		       oi.title_snapshot, oi.variant_name_snapshot, oi.unit_price, oi.qty, oi.subtotal,
		       EXISTS(SELECT 1 FROM reviews rv WHERE rv.order_item_id = oi.id) AS has_reviewed
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = $1
		ORDER BY oi.id ASC
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	items := make([]domain.OrderItem, 0)
	for itemRows.Next() {
		var it domain.OrderItem
		if err := itemRows.Scan(
			&it.ID, &it.OrderID, &it.ProductID, &it.ProductSlug, &it.VariantID,
			&it.TitleSnapshot, &it.VariantNameSnapshot, &it.UnitPrice, &it.Qty, &it.Subtotal, &it.HasReviewed,
		); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	if err := itemRows.Err(); err != nil {
		return nil, err
	}

	trackRows, err := r.db.Query(ctx, `
		SELECT id, order_id, status, message, occurred_at
		FROM order_tracking
		WHERE order_id = $1
		ORDER BY occurred_at ASC
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer trackRows.Close()

	tracking := make([]domain.OrderTracking, 0)
	for trackRows.Next() {
		var tr domain.OrderTracking
		if err := trackRows.Scan(&tr.ID, &tr.OrderID, &tr.Status, &tr.Message, &tr.OccurredAt); err != nil {
			return nil, err
		}
		tracking = append(tracking, tr)
	}
	if err := trackRows.Err(); err != nil {
		return nil, err
	}

	return &domain.OrderDetail{
		Order:    o,
		Items:    items,
		Tracking: tracking,
	}, nil
}

// refundOrderAtomic mengembalikan stok varian dan mengkredit Saldo Halu pembeli dalam transaksi yang sama.
func refundOrderAtomic(ctx context.Context, tx pgx.Tx, orderID uuid.UUID, newStatus, reason, trackingMsg string, actorID uuid.UUID) (*domain.Order, error) {
	var o domain.Order
	var storeOwnerID uuid.UUID
	err := tx.QueryRow(ctx, `
		SELECT o.id, o.order_no, o.checkout_group_id, o.user_id, o.store_id, s.name, s.owner_id,
		       o.status, o.subtotal, o.discount, o.shipping_cost, o.total,
		       o.address_snapshot, o.shipping_method_snapshot, o.created_at, o.updated_at
		FROM orders o
		JOIN stores s ON s.id = o.store_id
		WHERE o.id = $1
		FOR UPDATE OF o
	`, orderID).Scan(
		&o.ID, &o.OrderNo, &o.CheckoutGroupID, &o.UserID, &o.StoreID, &o.StoreName, &storeOwnerID,
		&o.Status, &o.Subtotal, &o.Discount, &o.ShippingCost, &o.Total,
		&o.AddressSnapshot, &o.ShippingMethodSnapshot, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}

	// Kembalikan stok terurut variant_id ASC
	rows, err := tx.Query(ctx, `SELECT variant_id, qty FROM order_items WHERE order_id = $1 ORDER BY variant_id ASC`, orderID)
	if err != nil {
		return nil, err
	}
	type vQty struct {
		vid uuid.UUID
		qty int
	}
	var items []vQty
	for rows.Next() {
		var x vQty
		if err := rows.Scan(&x.vid, &x.qty); err != nil {
			rows.Close()
			return nil, err
		}
		items = append(items, x)
	}
	rows.Close()

	for _, it := range items {
		if _, err := tx.Exec(ctx, `UPDATE product_variants SET stock = stock + $1, updated_at = NOW() WHERE id = $2`, it.qty, it.vid); err != nil {
			return nil, err
		}
	}

	// Refund ke dompet pembeli (dikecualikan dari batas max_wallet_balance sesuai PRD)
	var walletID uuid.UUID
	var balance int64
	if err := tx.QueryRow(ctx, `SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, o.UserID).Scan(&walletID, &balance); err != nil {
		return nil, err
	}
	newBalance := balance + o.Total
	note := fmt.Sprintf("Refund pesanan %s (%s)", o.OrderNo, reason)
	idem := fmt.Sprintf("refund-order-%s", o.ID.String())
	if _, err := tx.Exec(ctx, `
		INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, ref_type, ref_id, note, idempotency_key, created_by)
		VALUES ($1, 'credit', 'refund', $2, $3, 'order', $4, $5, $6, $7)
	`, walletID, o.Total, newBalance, o.ID, note, idem, actorID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, walletID); err != nil {
		return nil, err
	}

	if err := tx.QueryRow(ctx, `
		UPDATE orders
		SET status = $1, cancelled_reason = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING status, cancelled_reason, updated_at
	`, newStatus, reason, o.ID).Scan(&o.Status, &o.CancelledReason, &o.UpdatedAt); err != nil {
		return nil, err
	}

	_, _ = tx.Exec(ctx, `INSERT INTO order_tracking (order_id, status, message) VALUES ($1, $2, $3)`, o.ID, newStatus, trackingMsg)
	createNotification(ctx, tx, o.UserID, "Dana Pesanan Dikembalikan ("+o.OrderNo+")", fmt.Sprintf("Saldo Halu sebesar Rp Halu %d telah dikembalikan (%s).", o.Total, reason), "order", &o.ID)
	createNotification(ctx, tx, storeOwnerID, "Pesanan Dibatalkan/Refund ("+o.OrderNo+")", fmt.Sprintf("Pesanan %s berstatus %s: %s", o.OrderNo, newStatus, reason), "seller_order", &o.ID)

	return &o, nil
}

func (r *OrderRepository) CancelBuyerOrder(ctx context.Context, userID, orderID uuid.UUID, reason string) (*domain.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var ownerID uuid.UUID
	var status string
	err = tx.QueryRow(ctx, `SELECT user_id, status FROM orders WHERE id = $1 FOR UPDATE`, orderID).Scan(&ownerID, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	if ownerID != userID {
		return nil, response.NewAppError(http.StatusForbidden, "FORBIDDEN", "Bukan pemilik pesanan.", nil)
	}
	if status != "pending_confirmation" {
		return nil, response.NewAppError(http.StatusConflict, "INVALID_ORDER_STATE", "Pesanan hanya dapat dibatalkan saat menunggu konfirmasi penjual.", nil)
	}

	if reason == "" {
		reason = "Dibatalkan oleh pembeli sebelum diproses"
	}
	ord, err := refundOrderAtomic(ctx, tx, orderID, "cancelled", reason, "Pesanan dibatalkan oleh pembeli. Saldo Halu dikembalikan otomatis.", userID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return ord, nil
}

func (r *OrderRepository) CompleteBuyerOrder(ctx context.Context, userID, orderID uuid.UUID) (*domain.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var o domain.Order
	var storeOwnerID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT o.id, o.order_no, o.checkout_group_id, o.user_id, o.store_id, s.name, s.owner_id,
		       o.status, o.subtotal, o.discount, o.shipping_cost, o.total,
		       o.address_snapshot, o.shipping_method_snapshot, o.created_at, o.updated_at
		FROM orders o
		JOIN stores s ON s.id = o.store_id
		WHERE o.id = $1 FOR UPDATE OF o
	`, orderID).Scan(
		&o.ID, &o.OrderNo, &o.CheckoutGroupID, &o.UserID, &o.StoreID, &o.StoreName, &storeOwnerID,
		&o.Status, &o.Subtotal, &o.Discount, &o.ShippingCost, &o.Total,
		&o.AddressSnapshot, &o.ShippingMethodSnapshot, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	if o.UserID != userID {
		return nil, response.NewAppError(http.StatusForbidden, "FORBIDDEN", "Bukan pemilik pesanan.", nil)
	}
	if o.Status != "shipped" && o.Status != "in_transit" {
		return nil, response.NewAppError(http.StatusConflict, "INVALID_ORDER_STATE", "Pesanan hanya bisa diselesaikan saat sudah dikirim atau dalam perjalanan.", nil)
	}

	if err := tx.QueryRow(ctx, `
		UPDATE orders SET status = 'completed', completed_at = NOW(), updated_at = NOW()
		WHERE id = $1
		RETURNING status, completed_at, updated_at
	`, o.ID).Scan(&o.Status, &o.CompletedAt, &o.UpdatedAt); err != nil {
		return nil, err
	}

	// Update virtual_revenue toko & sold_count produk
	if err := finalizeCompletedOrderMetrics(ctx, tx, o.ID, o.StoreID, o.Total); err != nil {
		return nil, err
	}

	_, _ = tx.Exec(ctx, `INSERT INTO order_tracking (order_id, status, message) VALUES ($1, 'completed', 'Pembeli mengonfirmasi pesanan simulasi telah diterima.')`, o.ID)
	createNotification(ctx, tx, storeOwnerID, "Pesanan Selesai ("+o.OrderNo+")", fmt.Sprintf("Omzet Halu toko bertambah Rp Halu %d.", o.Total), "seller_order", &o.ID)

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepository) CreateReview(ctx context.Context, userID, orderItemID uuid.UUID, rating int, body string) (*domain.Review, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var productID, orderUserID uuid.UUID
	var orderStatus string
	err = tx.QueryRow(ctx, `
		SELECT oi.product_id, o.user_id, o.status
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE oi.id = $1
	`, orderItemID).Scan(&productID, &orderUserID, &orderStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ORDER_ITEM_NOT_FOUND", "Item pesanan tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	if orderUserID != userID {
		return nil, response.NewAppError(http.StatusForbidden, "FORBIDDEN", "Bukan pemilik pesanan.", nil)
	}
	if orderStatus != "completed" {
		return nil, response.NewAppError(http.StatusConflict, "INVALID_ORDER_STATE", "Ulasan hanya dapat diberikan untuk pesanan yang sudah selesai.", nil)
	}

	var rev domain.Review
	err = tx.QueryRow(ctx, `
		INSERT INTO reviews (order_item_id, product_id, user_id, rating, body)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, rating, body, created_at
	`, orderItemID, productID, userID, rating, body).Scan(&rev.ID, &rev.Rating, &rev.Body, &rev.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, response.NewAppError(http.StatusConflict, "ALREADY_REVIEWED", "Item pesanan ini sudah pernah diulas.", nil)
		}
		return nil, err
	}
	_ = tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, userID).Scan(&rev.UserName)

	// Recalculate product rating
	if _, err := tx.Exec(ctx, `
		UPDATE products
		SET rating_count = (SELECT COUNT(*) FROM reviews WHERE product_id = $1 AND status = 'published'),
		    rating_avg = COALESCE((SELECT AVG(rating)::numeric(3,2) FROM reviews WHERE product_id = $1 AND status = 'published'), 0),
		    updated_at = NOW()
		WHERE id = $1
	`, productID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &rev, nil
}

func (r *OrderRepository) ListNotifications(ctx context.Context, userID uuid.UUID, page, perPage int) ([]domain.Notification, int64, int64, error) {
	offset := (page - 1) * perPage
	var total, unread int64
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1`, userID).Scan(&total)
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`, userID).Scan(&unread)

	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, title, body, ref_type, ref_id, read_at, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, perPage, offset)
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()

	list := make([]domain.Notification, 0)
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Body, &n.RefType, &n.RefID, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, 0, 0, err
		}
		list = append(list, n)
	}
	return list, total, unread, rows.Err()
}

func (r *OrderRepository) MarkNotificationRead(ctx context.Context, userID, notifID uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `UPDATE notifications SET read_at = COALESCE(read_at, NOW()) WHERE id = $1 AND user_id = $2`, notifID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return response.NewAppError(http.StatusNotFound, "NOTIFICATION_NOT_FOUND", "Notifikasi tidak ditemukan.", nil)
	}
	return nil
}

func (r *OrderRepository) MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE notifications SET read_at = NOW() WHERE user_id = $1 AND read_at IS NULL`, userID)
	return err
}
