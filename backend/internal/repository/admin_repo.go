package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository struct {
	db *pgxpool.Pool
}

func NewAdminRepository(db *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) GetDashboardStats(ctx context.Context) (*domain.AdminDashboardStats, error) {
	var st domain.AdminDashboardStats
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&st.TotalUsers)
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM stores WHERE status = 'active'`).Scan(&st.ActiveStores)
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM orders WHERE (created_at AT TIME ZONE 'Asia/Jakarta')::date = (NOW() AT TIME ZONE 'Asia/Jakarta')::date`).Scan(&st.OrdersToday)
	_ = r.db.QueryRow(ctx, `SELECT COALESCE(SUM(balance), 0) FROM wallets`).Scan(&st.TotalCirculatingHalu)
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM topup_requests WHERE status = 'pending'`).Scan(&st.PendingTopups)

	var raw json.RawMessage
	if err := r.db.QueryRow(ctx, `SELECT value FROM settings WHERE key = 'topup_mode'`).Scan(&raw); err == nil {
		_ = json.Unmarshal(raw, &st.TopupMode)
	}
	if st.TopupMode == "" {
		st.TopupMode = "auto"
	}
	return &st, nil
}

type AdminUserRow struct {
	domain.User
	WalletBalance int64 `json:"wallet_balance"`
}

func (r *AdminRepository) ListUsers(ctx context.Context, query string, page, perPage int) ([]AdminUserRow, int64, error) {
	offset := (page - 1) * perPage
	q := strings.TrimSpace(query)
	var total int64
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM users
		WHERE ($1 = '' OR name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%')
	`, q).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT u.id, u.name, u.email, u.role, u.status, u.avatar_url, u.created_at, COALESCE(w.balance, 0)
		FROM users u
		LEFT JOIN wallets w ON w.user_id = u.id
		WHERE ($1 = '' OR u.name ILIKE '%' || $1 || '%' OR u.email ILIKE '%' || $1 || '%')
		ORDER BY u.created_at DESC
		LIMIT $2 OFFSET $3
	`, q, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]AdminUserRow, 0)
	for rows.Next() {
		var item AdminUserRow
		if err := rows.Scan(&item.ID, &item.Name, &item.Email, &item.Role, &item.Status, &item.AvatarURL, &item.CreatedAt, &item.WalletBalance); err != nil {
			return nil, 0, err
		}
		list = append(list, item)
	}
	return list, total, rows.Err()
}

func (r *AdminRepository) SetUserStatus(ctx context.Context, adminID, targetUserID uuid.UUID, status, reason, ip string) error {
	if adminID == targetUserID && status == "suspended" {
		return response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Admin tidak dapat menonaktifkan akunnya sendiri.", nil)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var prevStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM users WHERE id = $1 FOR UPDATE`, targetUserID).Scan(&prevStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "Pengguna tidak ditemukan.", nil)
		}
		return err
	}

	if status == "suspended" {
		if _, err := tx.Exec(ctx, `
			UPDATE users SET status = 'suspended', token_version = token_version + 1, updated_at = NOW() WHERE id = $1
		`, targetUserID); err != nil {
			return err
		}
		_, _ = tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, targetUserID)
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE users SET status = 'active', updated_at = NOW() WHERE id = $1
		`, targetUserID); err != nil {
			return err
		}
	}

	if err := insertAuditLog(ctx, tx, adminID, "user_"+status, "user", targetUserID.String(), map[string]any{"status": prevStatus}, map[string]any{"status": status}, reason, ip); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AdminRepository) ResetUserPassword(ctx context.Context, adminID, targetUserID uuid.UUID, newHash, ip string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE users SET password_hash = $1, token_version = token_version + 1, updated_at = NOW() WHERE id = $2
	`, newHash, targetUserID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return response.NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "Pengguna tidak ditemukan.", nil)
	}
	_, _ = tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, targetUserID)
	if err := insertAuditLog(ctx, tx, adminID, "user_reset_password", "user", targetUserID.String(), nil, map[string]any{"password_reset": true}, "Reset oleh admin", ip); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type DeleteUserResult struct {
	Deleted         bool   `json:"deleted"`
	DeletedName     string `json:"deleted_name"`
	DeletedStore    string `json:"deleted_store,omitempty"`
	DeletedProducts int    `json:"deleted_products"`
}

type deletedProductItem struct {
	ID     uuid.UUID `json:"id"`
	Title  string    `json:"title"`
	Slug   string    `json:"slug"`
	Status string    `json:"status"`
}

func (r *AdminRepository) DeleteUser(ctx context.Context, adminID, targetUserID uuid.UUID, reason, ip string) (*DeleteUserResult, error) {
	if adminID == targetUserID {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Admin tidak dapat menghapus akunnya sendiri.", nil)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var name, email, role, status string
	if err := tx.QueryRow(ctx, `
		SELECT name, email, role, status
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, targetUserID).Scan(&name, &email, &role, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "Pengguna tidak ditemukan.", nil)
		}
		return nil, err
	}

	if role == "super_admin" {
		return nil, response.NewAppError(http.StatusForbidden, "FORBIDDEN", "Akun super_admin tidak dapat dihapus.", nil)
	}

	var storeID uuid.UUID
	var storeName, storeSlug, storeStatus string
	hasStore := false
	err = tx.QueryRow(ctx, `
		SELECT id, name, slug, status
		FROM stores
		WHERE owner_id = $1
		FOR UPDATE
	`, targetUserID).Scan(&storeID, &storeName, &storeSlug, &storeStatus)
	if err == nil {
		hasStore = true
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	// Hapus ulasan dan penukaran voucher milik user sebelum menghapus order/produk/user
	if _, err := tx.Exec(ctx, `DELETE FROM reviews WHERE user_id = $1`, targetUserID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM voucher_redemptions WHERE user_id = $1`, targetUserID); err != nil {
		return nil, err
	}

	deletedProducts := make([]deletedProductItem, 0)
	if hasStore {
		rows, err := tx.Query(ctx, `
			SELECT id, title, slug, status
			FROM products
			WHERE store_id = $1
			FOR UPDATE
		`, storeID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var p deletedProductItem
			if scanErr := rows.Scan(&p.ID, &p.Title, &p.Slug, &p.Status); scanErr != nil {
				rows.Close()
				return nil, scanErr
			}
			deletedProducts = append(deletedProducts, p)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()

		// Hapus pesanan dan item pesanan yang terkait dengan toko/produk ini (order_items & order_tracking cascade dari orders)
		if _, err := tx.Exec(ctx, `DELETE FROM orders WHERE store_id = $1`, storeID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM order_items WHERE product_id IN (SELECT id FROM products WHERE store_id = $1)`, storeID); err != nil {
			return nil, err
		}

		if _, err := tx.Exec(ctx, `DELETE FROM products WHERE store_id = $1`, storeID); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return nil, response.NewAppError(http.StatusConflict, "PRODUCT_IN_USE", "Produk milik toko masih terhubung dengan data lain sehingga tidak dapat dihapus permanen.", nil)
			}
			return nil, err
		}

		if _, err := tx.Exec(ctx, `DELETE FROM stores WHERE id = $1`, storeID); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return nil, response.NewAppError(http.StatusConflict, "STORE_IN_USE", "Toko masih terhubung dengan data lain sehingga tidak dapat dihapus permanen.", nil)
			}
			return nil, err
		}
	}

	// Hapus pesanan, checkout_groups, klaim harian, topup, dan dompet milik user sesuai urutan FK (ON DELETE RESTRICT)
	if _, err := tx.Exec(ctx, `DELETE FROM orders WHERE user_id = $1`, targetUserID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM checkout_groups WHERE user_id = $1`, targetUserID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM daily_claims WHERE user_id = $1`, targetUserID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM topup_requests WHERE user_id = $1`, targetUserID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM wallet_transactions WHERE wallet_id IN (SELECT id FROM wallets WHERE user_id = $1)`, targetUserID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM wallets WHERE user_id = $1`, targetUserID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, targetUserID); err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, targetUserID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, response.NewAppError(http.StatusConflict, "USER_IN_USE", "Pengguna masih terhubung dengan data lain ("+pgErr.ConstraintName+") sehingga tidak dapat dihapus permanen.", nil)
		}
		return nil, err
	}

	if reason == "" {
		reason = "Hapus akun pengguna beserta toko dan produk oleh admin"
	}

	var storeSnapshot any
	if hasStore {
		storeSnapshot = map[string]any{
			"id":     storeID,
			"name":   storeName,
			"slug":   storeSlug,
			"status": storeStatus,
		}
	}

	beforeData := map[string]any{
		"name":     name,
		"email":    email,
		"role":     role,
		"status":   status,
		"store":    storeSnapshot,
		"products": deletedProducts,
	}
	afterData := map[string]any{
		"deleted":          true,
		"deleted_products": len(deletedProducts),
	}

	if err := insertAuditLog(ctx, tx, adminID, "user_delete_cascade", "user", targetUserID.String(), beforeData, afterData, reason, ip); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &DeleteUserResult{
		Deleted:         true,
		DeletedName:     name,
		DeletedStore:    storeName,
		DeletedProducts: len(deletedProducts),
	}, nil
}

func (r *AdminRepository) ListStores(ctx context.Context, page, perPage int) ([]domain.Store, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM stores`).Scan(&total)

	rows, err := r.db.Query(ctx, `
		SELECT id, owner_id, name, slug, city, description, logo_url, virtual_revenue, status
		FROM stores ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]domain.Store, 0)
	for rows.Next() {
		var s domain.Store
		if err := rows.Scan(&s.ID, &s.OwnerID, &s.Name, &s.Slug, &s.City, &s.Description, &s.LogoURL, &s.VirtualRevenue, &s.Status); err != nil {
			return nil, 0, err
		}
		list = append(list, s)
	}
	return list, total, rows.Err()
}

func (r *AdminRepository) SetStoreStatus(ctx context.Context, adminID, storeID uuid.UUID, status, reason, ip string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var prev string
	if err := tx.QueryRow(ctx, `SELECT status FROM stores WHERE id = $1 FOR UPDATE`, storeID).Scan(&prev); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NewAppError(http.StatusNotFound, "STORE_NOT_FOUND", "Toko tidak ditemukan.", nil)
		}
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE stores SET status = $1, updated_at = NOW() WHERE id = $2`, status, storeID); err != nil {
		return err
	}
	if err := insertAuditLog(ctx, tx, adminID, "store_"+status, "store", storeID.String(), map[string]any{"status": prev}, map[string]any{"status": status}, reason, ip); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type AdminProductRow struct {
	ID         uuid.UUID `json:"id"`
	Title      string    `json:"title"`
	Slug       string    `json:"slug"`
	Status     string    `json:"status"`
	MOQ        int       `json:"moq"`
	IsFeatured bool      `json:"is_featured"`
	SoldCount  int       `json:"sold_count"`
	StoreName  string    `json:"store_name"`
	Category   string    `json:"category_name"`
}

func (r *AdminRepository) ListProducts(ctx context.Context, page, perPage int) ([]AdminProductRow, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM products`).Scan(&total)

	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.title, p.slug, p.status, p.moq, p.is_featured, p.sold_count, s.name, c.name
		FROM products p
		JOIN stores s ON s.id = p.store_id
		JOIN categories c ON c.id = p.category_id
		ORDER BY p.created_at DESC
		LIMIT $1 OFFSET $2
	`, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]AdminProductRow, 0)
	for rows.Next() {
		var item AdminProductRow
		if err := rows.Scan(&item.ID, &item.Title, &item.Slug, &item.Status, &item.MOQ, &item.IsFeatured, &item.SoldCount, &item.StoreName, &item.Category); err != nil {
			return nil, 0, err
		}
		list = append(list, item)
	}
	return list, total, rows.Err()
}

func (r *AdminRepository) ModerateProduct(ctx context.Context, adminID, productID uuid.UUID, status string, isFeatured *bool, reason, ip string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var prevStatus string
	var prevFeat bool
	if err := tx.QueryRow(ctx, `SELECT status, is_featured FROM products WHERE id = $1 FOR UPDATE`, productID).Scan(&prevStatus, &prevFeat); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NewAppError(http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produk tidak ditemukan.", nil)
		}
		return err
	}

	nextStatus := prevStatus
	if status != "" {
		nextStatus = status
	}
	nextFeat := prevFeat
	if isFeatured != nil {
		nextFeat = *isFeatured
	}
	if _, err := tx.Exec(ctx, `UPDATE products SET status = $1, is_featured = $2, updated_at = NOW() WHERE id = $3`, nextStatus, nextFeat, productID); err != nil {
		return err
	}
	if err := insertAuditLog(ctx, tx, adminID, "product_moderate", "product", productID.String(), map[string]any{"status": prevStatus, "is_featured": prevFeat}, map[string]any{"status": nextStatus, "is_featured": nextFeat}, reason, ip); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AdminRepository) CreateCategory(ctx context.Context, adminID uuid.UUID, parentID *uuid.UUID, name string, sortOrder int, ip string) (*domain.Category, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var c domain.Category
	err = tx.QueryRow(ctx, `
		INSERT INTO categories (parent_id, name, slug, sort_order)
		VALUES ($1, $2, $3, $4)
		RETURNING id, parent_id, name, slug, sort_order
	`, parentID, name, slugify(name), sortOrder).Scan(&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.SortOrder)
	if err != nil {
		return nil, err
	}
	_ = insertAuditLog(ctx, tx, adminID, "category_create", "category", c.ID.String(), nil, c, "", ip)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *AdminRepository) UpdateCategory(ctx context.Context, adminID, catID uuid.UUID, name string, sortOrder int, isActive bool, ip string) (*domain.Category, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var c domain.Category
	err = tx.QueryRow(ctx, `
		UPDATE categories SET name = $1, sort_order = $2, is_active = $3
		WHERE id = $4
		RETURNING id, parent_id, name, slug, sort_order
	`, name, sortOrder, isActive, catID).Scan(&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "CATEGORY_NOT_FOUND", "Kategori tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	_ = insertAuditLog(ctx, tx, adminID, "category_update", "category", c.ID.String(), nil, c, "", ip)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *AdminRepository) DeleteCategory(ctx context.Context, catID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM categories WHERE id = $1`, catID)
	if err != nil {
		return response.NewAppError(http.StatusConflict, "CATEGORY_IN_USE", "Kategori masih digunakan oleh produk atau sub-kategori.", nil)
	}
	return nil
}

func (r *AdminRepository) ListOrders(ctx context.Context, status string, page, perPage int) ([]domain.Order, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM orders WHERE ($1 = '' OR status = $1)`, status).Scan(&total)

	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.order_no, o.checkout_group_id, o.user_id, u.name, o.store_id, s.name,
		       o.status, o.subtotal, o.discount, o.shipping_cost, o.total,
		       o.address_snapshot, o.shipping_method_snapshot, o.cancelled_reason, o.completed_at, o.created_at, o.updated_at
		FROM orders o
		JOIN users u ON u.id = o.user_id
		JOIN stores s ON s.id = o.store_id
		WHERE ($1 = '' OR o.status = $1)
		ORDER BY o.created_at DESC
		LIMIT $2 OFFSET $3
	`, status, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]domain.Order, 0)
	for rows.Next() {
		var o domain.Order
		if err := rows.Scan(
			&o.ID, &o.OrderNo, &o.CheckoutGroupID, &o.UserID, &o.BuyerName, &o.StoreID, &o.StoreName,
			&o.Status, &o.Subtotal, &o.Discount, &o.ShippingCost, &o.Total,
			&o.AddressSnapshot, &o.ShippingMethodSnapshot, &o.CancelledReason, &o.CompletedAt, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, o)
	}
	return list, total, rows.Err()
}

func (r *AdminRepository) UpdateOrderStatus(ctx context.Context, adminID, orderID uuid.UUID, status, note, ip string) (*domain.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var o domain.Order
	err = tx.QueryRow(ctx, `
		SELECT id, order_no, checkout_group_id, user_id, store_id, status, subtotal, discount, shipping_cost, total,
		       address_snapshot, shipping_method_snapshot, created_at, updated_at
		FROM orders WHERE id = $1 FOR UPDATE
	`, orderID).Scan(
		&o.ID, &o.OrderNo, &o.CheckoutGroupID, &o.UserID, &o.StoreID, &o.Status,
		&o.Subtotal, &o.Discount, &o.ShippingCost, &o.Total,
		&o.AddressSnapshot, &o.ShippingMethodSnapshot, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	prevStatus := o.Status

	if err := tx.QueryRow(ctx, `
		UPDATE orders
		SET status = $1,
		    completed_at = CASE WHEN $1 = 'completed' AND completed_at IS NULL THEN NOW() ELSE completed_at END,
		    updated_at = NOW()
		WHERE id = $2
		RETURNING status, completed_at, updated_at
	`, status, o.ID).Scan(&o.Status, &o.CompletedAt, &o.UpdatedAt); err != nil {
		return nil, err
	}
	if status == "completed" && prevStatus != "completed" {
		if err := finalizeCompletedOrderMetrics(ctx, tx, o.ID, o.StoreID, o.Total); err != nil {
			return nil, err
		}
	}
	if note == "" {
		note = fmt.Sprintf("Status pesanan diubah oleh admin menjadi %s.", status)
	}
	_, _ = tx.Exec(ctx, `INSERT INTO order_tracking (order_id, status, message) VALUES ($1, $2, $3)`, o.ID, status, note)
	_ = insertAuditLog(ctx, tx, adminID, "order_update_status", "order", o.ID.String(), map[string]any{"status": prevStatus}, map[string]any{"status": status}, note, ip)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *AdminRepository) RefundOrder(ctx context.Context, adminID, orderID uuid.UUID, reason, ip string) (*domain.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1 FOR UPDATE`, orderID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NewAppError(http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan tidak ditemukan.", nil)
		}
		return nil, err
	}
	if status == "cancelled" || status == "refunded" || status == "completed" {
		return nil, response.NewAppError(http.StatusConflict, "INVALID_ORDER_STATE", "Pesanan tidak bisa di-refund pada status saat ini.", nil)
	}
	if reason == "" {
		reason = "Refund darurat oleh Super Admin"
	}
	ord, err := refundOrderAtomic(ctx, tx, orderID, "refunded", reason, "Admin memproses refund darurat. Saldo Halu telah dikembalikan.", adminID)
	if err != nil {
		return nil, err
	}
	_ = insertAuditLog(ctx, tx, adminID, "order_refund", "order", orderID.String(), map[string]any{"status": status}, map[string]any{"status": "refunded"}, reason, ip)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return ord, nil
}

type AdminTopupRow struct {
	domain.TopupRequest
	UserName  string `json:"user_name"`
	UserEmail string `json:"user_email"`
}

func (r *AdminRepository) ListTopups(ctx context.Context, status string, page, perPage int) ([]AdminTopupRow, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM topup_requests WHERE ($1 = '' OR status = $1)`, status).Scan(&total)

	rows, err := r.db.Query(ctx, `
		SELECT tr.id, tr.user_id, u.name, u.email, tr.amount, tr.status, tr.mode,
		       tr.halu_payment_code, tr.channel_label, tr.note, tr.reviewed_at, tr.created_at
		FROM topup_requests tr
		JOIN users u ON u.id = tr.user_id
		WHERE ($1 = '' OR tr.status = $1)
		ORDER BY tr.created_at DESC
		LIMIT $2 OFFSET $3
	`, status, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]AdminTopupRow, 0)
	for rows.Next() {
		var t AdminTopupRow
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.UserName, &t.UserEmail, &t.Amount, &t.Status, &t.Mode,
			&t.HaluPaymentCode, &t.ChannelLabel, &t.Note, &t.ReviewedAt, &t.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, t)
	}
	return list, total, rows.Err()
}

func (r *AdminRepository) ReviewTopup(ctx context.Context, adminID, topupID uuid.UUID, approve bool, note, ip string) (*domain.TopupRequest, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var t domain.TopupRequest
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, amount, status, mode, halu_payment_code, channel_label, note, reviewed_at, created_at
		FROM topup_requests WHERE id = $1 FOR UPDATE
	`, topupID).Scan(&t.ID, &t.UserID, &t.Amount, &t.Status, &t.Mode, &t.HaluPaymentCode, &t.ChannelLabel, &t.Note, &t.ReviewedAt, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "TOPUP_NOT_FOUND", "Permintaan top up tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	if t.Status != "pending" {
		return nil, response.NewAppError(http.StatusConflict, "INVALID_STATE", "Permintaan top up sudah diproses sebelumnya.", nil)
	}

	nextStatus := "rejected"
	if approve {
		nextStatus = "approved"
		var walletID uuid.UUID
		var balance int64
		if err := tx.QueryRow(ctx, `SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, t.UserID).Scan(&walletID, &balance); err != nil {
			return nil, err
		}
		newBalance := balance + t.Amount
		txNote := fmt.Sprintf("Top Up Halu disetujui admin (%s)", t.HaluPaymentCode)
		if _, err := tx.Exec(ctx, `
			INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, ref_type, ref_id, note, idempotency_key, created_by)
			VALUES ($1, 'credit', 'topup', $2, $3, 'topup_request', $4, $5, $6, $7)
		`, walletID, t.Amount, newBalance, t.ID, txNote, "admin-topup-"+t.ID.String(), adminID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, walletID); err != nil {
			return nil, err
		}
		createNotification(ctx, tx, t.UserID, "Top Up Halu Disetujui", fmt.Sprintf("Saldo Halu +Rp Halu %d telah dikreditkan (%s).", t.Amount, t.HaluPaymentCode), "wallet", &t.ID)
	} else {
		createNotification(ctx, tx, t.UserID, "Top Up Halu Ditolak", fmt.Sprintf("Permintaan top up %s ditolak: %s", t.HaluPaymentCode, note), "wallet", &t.ID)
	}

	if err := tx.QueryRow(ctx, `
		UPDATE topup_requests SET status = $1, reviewed_by = $2, reviewed_at = NOW(), note = NULLIF($3, '')
		WHERE id = $4
		RETURNING status, note, reviewed_at
	`, nextStatus, adminID, note, t.ID).Scan(&t.Status, &t.Note, &t.ReviewedAt); err != nil {
		return nil, err
	}

	_ = insertAuditLog(ctx, tx, adminID, "topup_"+nextStatus, "topup_request", t.ID.String(), map[string]any{"status": "pending"}, map[string]any{"status": nextStatus}, note, ip)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *AdminRepository) AdjustWallet(ctx context.Context, adminID, targetUserID uuid.UUID, direction string, amount int64, reason, ip string) (*domain.WalletTransaction, int64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	var walletID uuid.UUID
	var balance int64
	if err := tx.QueryRow(ctx, `SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, targetUserID).Scan(&walletID, &balance); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, 0, response.NewAppError(http.StatusNotFound, "WALLET_NOT_FOUND", "Dompet pengguna tidak ditemukan.", nil)
		}
		return nil, 0, err
	}

	newBalance := balance + amount
	if direction == "debit" {
		if balance < amount {
			return nil, 0, response.NewAppError(http.StatusConflict, "INSUFFICIENT_HALU_BALANCE", "Saldo pengguna tidak mencukupi untuk pengurangan tersebut.", nil)
		}
		newBalance = balance - amount
	}

	var wtx domain.WalletTransaction
	note := fmt.Sprintf("Penyesuaian Admin: %s", reason)
	err = tx.QueryRow(ctx, `
		INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, ref_type, note, created_by)
		VALUES ($1, $2, 'admin_adjust', $3, $4, 'admin', $5, $6)
		RETURNING id, wallet_id, direction, type, amount, balance_after, ref_type, ref_id, note, created_at
	`, walletID, direction, amount, newBalance, note, adminID).Scan(
		&wtx.ID, &wtx.WalletID, &wtx.Direction, &wtx.Type, &wtx.Amount,
		&wtx.BalanceAfter, &wtx.RefType, &wtx.RefID, &wtx.Note, &wtx.CreatedAt,
	)
	if err != nil {
		return nil, 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, walletID); err != nil {
		return nil, 0, err
	}

	createNotification(ctx, tx, targetUserID, "Penyesuaian Saldo Halu oleh Admin", fmt.Sprintf("Saldo Anda %s Rp Halu %d. Alasan: %s", direction, amount, reason), "wallet", &wtx.ID)
	_ = insertAuditLog(ctx, tx, adminID, "wallet_adjust", "wallet", walletID.String(), map[string]any{"balance": balance}, map[string]any{"balance": newBalance, "direction": direction, "amount": amount}, reason, ip)

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	return &wtx, newBalance, nil
}

type AdminLedgerRow struct {
	domain.WalletTransaction
	UserName  string `json:"user_name"`
	UserEmail string `json:"user_email"`
}

func (r *AdminRepository) ListLedger(ctx context.Context, page, perPage int) ([]AdminLedgerRow, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM wallet_transactions`).Scan(&total)

	rows, err := r.db.Query(ctx, `
		SELECT wt.id, wt.wallet_id, u.name, u.email, wt.direction, wt.type, wt.amount, wt.balance_after,
		       wt.ref_type, wt.ref_id, wt.note, wt.created_at
		FROM wallet_transactions wt
		JOIN wallets w ON w.id = wt.wallet_id
		JOIN users u ON u.id = w.user_id
		ORDER BY wt.created_at DESC
		LIMIT $1 OFFSET $2
	`, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]AdminLedgerRow, 0)
	for rows.Next() {
		var row AdminLedgerRow
		if err := rows.Scan(
			&row.ID, &row.WalletID, &row.UserName, &row.UserEmail, &row.Direction, &row.Type, &row.Amount,
			&row.BalanceAfter, &row.RefType, &row.RefID, &row.Note, &row.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		list = append(list, row)
	}
	return list, total, rows.Err()
}

type LedgerMismatch struct {
	WalletID        uuid.UUID `json:"wallet_id"`
	UserEmail       string    `json:"user_email"`
	RecordedBalance int64     `json:"recorded_balance"`
	LedgerBalance   int64     `json:"ledger_balance"`
}

func (r *AdminRepository) ReconcileLedger(ctx context.Context) (map[string]any, error) {
	rows, err := r.db.Query(ctx, `
		SELECT w.id, u.email, w.balance,
		       COALESCE(SUM(CASE WHEN wt.direction = 'credit' THEN wt.amount ELSE -wt.amount END), 0) AS ledger_balance
		FROM wallets w
		JOIN users u ON u.id = w.user_id
		LEFT JOIN wallet_transactions wt ON wt.wallet_id = w.id
		GROUP BY w.id, u.email, w.balance
		HAVING w.balance <> COALESCE(SUM(CASE WHEN wt.direction = 'credit' THEN wt.amount ELSE -wt.amount END), 0)
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	mismatches := make([]LedgerMismatch, 0)
	for rows.Next() {
		var m LedgerMismatch
		if err := rows.Scan(&m.WalletID, &m.UserEmail, &m.RecordedBalance, &m.LedgerBalance); err != nil {
			return nil, err
		}
		mismatches = append(mismatches, m)
	}
	var totalWallets int64
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM wallets`).Scan(&totalWallets)
	return map[string]any{
		"checked_at":     time.Now(),
		"total_wallets":  totalWallets,
		"mismatch_count": len(mismatches),
		"mismatches":     mismatches,
		"healthy":        len(mismatches) == 0,
	}, rows.Err()
}

func (r *AdminRepository) ListVouchers(ctx context.Context) ([]domain.Voucher, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, purpose, discount_type, value, max_discount, min_spend, quota, used, per_user_limit, starts_at, ends_at, is_active, created_at
		FROM vouchers ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.Voucher, 0)
	for rows.Next() {
		var v domain.Voucher
		if err := rows.Scan(&v.ID, &v.Code, &v.Purpose, &v.DiscountType, &v.Value, &v.MaxDiscount, &v.MinSpend, &v.Quota, &v.Used, &v.PerUserLimit, &v.StartsAt, &v.EndsAt, &v.IsActive, &v.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *AdminRepository) CreateVoucher(ctx context.Context, adminID uuid.UUID, v domain.Voucher, ip string) (*domain.Voucher, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var out domain.Voucher
	err = tx.QueryRow(ctx, `
		INSERT INTO vouchers (code, purpose, discount_type, value, max_discount, min_spend, quota, per_user_limit, starts_at, ends_at, is_active)
		VALUES (UPPER($1), $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, code, purpose, discount_type, value, max_discount, min_spend, quota, used, per_user_limit, starts_at, ends_at, is_active, created_at
	`, v.Code, v.Purpose, v.DiscountType, v.Value, v.MaxDiscount, v.MinSpend, v.Quota, v.PerUserLimit, v.StartsAt, v.EndsAt, v.IsActive).Scan(
		&out.ID, &out.Code, &out.Purpose, &out.DiscountType, &out.Value, &out.MaxDiscount, &out.MinSpend, &out.Quota, &out.Used, &out.PerUserLimit, &out.StartsAt, &out.EndsAt, &out.IsActive, &out.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, response.NewAppError(http.StatusConflict, "DUPLICATE_VOUCHER", "Kode voucher sudah ada.", nil)
		}
		return nil, err
	}
	_ = insertAuditLog(ctx, tx, adminID, "voucher_create", "voucher", out.ID.String(), nil, out, "", ip)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *AdminRepository) UpdateVoucher(ctx context.Context, id uuid.UUID, quota, perUserLimit int, isActive bool) (*domain.Voucher, error) {
	var out domain.Voucher
	err := r.db.QueryRow(ctx, `
		UPDATE vouchers SET quota = $1, per_user_limit = $2, is_active = $3
		WHERE id = $4
		RETURNING id, code, purpose, discount_type, value, max_discount, min_spend, quota, used, per_user_limit, starts_at, ends_at, is_active, created_at
	`, quota, perUserLimit, isActive, id).Scan(
		&out.ID, &out.Code, &out.Purpose, &out.DiscountType, &out.Value, &out.MaxDiscount, &out.MinSpend, &out.Quota, &out.Used, &out.PerUserLimit, &out.StartsAt, &out.EndsAt, &out.IsActive, &out.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "VOUCHER_NOT_FOUND", "Voucher tidak ditemukan.", nil)
	}
	return &out, err
}

func (r *AdminRepository) DeleteVoucher(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM vouchers WHERE id = $1`, id)
	return err
}

func (r *AdminRepository) ListBanners(ctx context.Context) ([]domain.Banner, error) {
	rows, err := r.db.Query(ctx, `SELECT id, title, image_url, link_url, sort_order, active FROM banners ORDER BY sort_order ASC, created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]domain.Banner, 0)
	for rows.Next() {
		var b domain.Banner
		if err := rows.Scan(&b.ID, &b.Title, &b.ImageURL, &b.LinkURL, &b.SortOrder, &b.Active); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func (r *AdminRepository) CreateBanner(ctx context.Context, b domain.Banner, active bool) (*domain.Banner, error) {
	var out domain.Banner
	err := r.db.QueryRow(ctx, `
		INSERT INTO banners (title, image_url, link_url, sort_order, active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, image_url, link_url, sort_order, active
	`, b.Title, b.ImageURL, b.LinkURL, b.SortOrder, active).Scan(&out.ID, &out.Title, &out.ImageURL, &out.LinkURL, &out.SortOrder, &out.Active)
	return &out, err
}

func (r *AdminRepository) UpdateBanner(ctx context.Context, id uuid.UUID, b domain.Banner, active bool) (*domain.Banner, error) {
	var out domain.Banner
	err := r.db.QueryRow(ctx, `
		UPDATE banners SET title = $1, image_url = $2, link_url = $3, sort_order = $4, active = $5
		WHERE id = $6
		RETURNING id, title, image_url, link_url, sort_order, active
	`, b.Title, b.ImageURL, b.LinkURL, b.SortOrder, active, id).Scan(&out.ID, &out.Title, &out.ImageURL, &out.LinkURL, &out.SortOrder, &out.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "BANNER_NOT_FOUND", "Banner tidak ditemukan.", nil)
	}
	return &out, err
}

func (r *AdminRepository) DeleteBanner(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM banners WHERE id = $1`, id)
	return err
}

func (r *AdminRepository) ListAuditLogs(ctx context.Context, page, perPage int) ([]domain.AuditLog, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs`).Scan(&total)

	rows, err := r.db.Query(ctx, `
		SELECT al.id, al.admin_id, u.name, al.action, al.entity, al.entity_id, al.before_data, al.after_data, al.reason, al.created_at
		FROM audit_logs al
		JOIN users u ON u.id = al.admin_id
		ORDER BY al.created_at DESC
		LIMIT $1 OFFSET $2
	`, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]domain.AuditLog, 0)
	for rows.Next() {
		var al domain.AuditLog
		if err := rows.Scan(&al.ID, &al.AdminID, &al.AdminName, &al.Action, &al.Entity, &al.EntityID, &al.BeforeData, &al.AfterData, &al.Reason, &al.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, al)
	}
	return list, total, rows.Err()
}

func (r *AdminRepository) GetSettings(ctx context.Context) (map[string]any, error) {
	rows, err := r.db.Query(ctx, `SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make(map[string]any)
	for rows.Next() {
		var k string
		var raw json.RawMessage
		if err := rows.Scan(&k, &raw); err != nil {
			return nil, err
		}
		var v any
		_ = json.Unmarshal(raw, &v)
		res[k] = v
	}
	return res, rows.Err()
}

func (r *AdminRepository) UpdateSettings(ctx context.Context, adminID uuid.UUID, updates map[string]any, ip string) (map[string]any, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	for k, v := range updates {
		raw, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO settings (key, value, updated_by, updated_at)
			VALUES ($1, $2, $3, NOW())
			ON CONFLICT (key) DO UPDATE SET value = $2, updated_by = $3, updated_at = NOW()
		`, k, raw, adminID); err != nil {
			return nil, err
		}
	}

	_ = insertAuditLog(ctx, tx, adminID, "settings_update", "settings", "global", nil, updates, "Pengaturan sistem diperbarui", ip)
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetSettings(ctx)
}
