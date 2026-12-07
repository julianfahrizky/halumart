package repository

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type SellerRepository struct {
	db *pgxpool.Pool
}

func NewSellerRepository(db *pgxpool.Pool) *SellerRepository {
	return &SellerRepository{db: db}
}

func (r *SellerRepository) getOwnedStore(ctx context.Context, userID uuid.UUID) (*domain.Store, error) {
	var s domain.Store
	err := r.db.QueryRow(ctx, `
		SELECT id, owner_id, name, slug, city, description, logo_url, virtual_revenue, status
		FROM stores WHERE owner_id = $1
	`, userID).Scan(&s.ID, &s.OwnerID, &s.Name, &s.Slug, &s.City, &s.Description, &s.LogoURL, &s.VirtualRevenue, &s.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "STORE_NOT_FOUND", "Anda belum memiliki toko. Silakan buka toko terlebih dahulu.", nil)
	}
	return &s, err
}

func (r *SellerRepository) CreateStore(ctx context.Context, userID uuid.UUID, name, city, description, logoURL string) (*domain.Store, error) {
	slug := fmt.Sprintf("%s-%04d", slugify(name), rand.Intn(9000)+1000)
	var logoPtr *string
	if logoURL != "" {
		logoPtr = &logoURL
	}
	var s domain.Store
	err := r.db.QueryRow(ctx, `
		INSERT INTO stores (owner_id, name, slug, city, description, logo_url, status)
		VALUES ($1, $2, $3, $4, $5, $6, 'active')
		RETURNING id, owner_id, name, slug, city, description, logo_url, virtual_revenue, status
	`, userID, name, slug, city, description, logoPtr).Scan(
		&s.ID, &s.OwnerID, &s.Name, &s.Slug, &s.City, &s.Description, &s.LogoURL, &s.VirtualRevenue, &s.Status,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, response.NewAppError(http.StatusConflict, "STORE_ALREADY_EXISTS", "Satu akun maksimal memiliki 1 toko di MVP.", nil)
		}
		return nil, err
	}
	return &s, nil
}

func (r *SellerRepository) GetStore(ctx context.Context, userID uuid.UUID) (*domain.Store, error) {
	return r.getOwnedStore(ctx, userID)
}

func (r *SellerRepository) UpdateStore(ctx context.Context, userID uuid.UUID, name, city, description, logoURL string) (*domain.Store, error) {
	var logoPtr *string
	if logoURL != "" {
		logoPtr = &logoURL
	}
	var s domain.Store
	err := r.db.QueryRow(ctx, `
		UPDATE stores
		SET name = $1, city = $2, description = $3, logo_url = $4, updated_at = NOW()
		WHERE owner_id = $5
		RETURNING id, owner_id, name, slug, city, description, logo_url, virtual_revenue, status
	`, name, city, description, logoPtr, userID).Scan(
		&s.ID, &s.OwnerID, &s.Name, &s.Slug, &s.City, &s.Description, &s.LogoURL, &s.VirtualRevenue, &s.Status,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "STORE_NOT_FOUND", "Toko tidak ditemukan.", nil)
	}
	return &s, err
}

type SellerProductInput struct {
	CategoryID  uuid.UUID          `json:"category_id"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Status      string             `json:"status"`
	MOQ         int                `json:"moq"`
	Thumbnail   string             `json:"thumbnail"`
	Variants    []SellerVariantIn  `json:"variants"`
	PriceTiers  []SellerTierIn     `json:"price_tiers"`
}

type SellerVariantIn struct {
	ID       *uuid.UUID `json:"id,omitempty"`
	SKU      string     `json:"sku"`
	Name     string     `json:"name"`
	Stock    int        `json:"stock"`
	IsActive bool       `json:"is_active"`
}

type SellerTierIn struct {
	MinQty int   `json:"min_qty"`
	MaxQty *int  `json:"max_qty"`
	Price  int64 `json:"price"`
}

type SellerProductItem struct {
	ID         uuid.UUID               `json:"id"`
	CategoryID uuid.UUID               `json:"category_id"`
	Category   string                  `json:"category_name"`
	Title      string                  `json:"title"`
	Slug       string                  `json:"slug"`
	Description string                 `json:"description"`
	Status     string                  `json:"status"`
	MOQ        int                     `json:"moq"`
	SoldCount  int                     `json:"sold_count"`
	Thumbnail  *string                 `json:"thumbnail"`
	Variants   []domain.ProductVariant `json:"variants"`
	PriceTiers []domain.PriceTier      `json:"price_tiers"`
	CreatedAt  any                     `json:"created_at"`
}

func (r *SellerRepository) ListProducts(ctx context.Context, userID uuid.UUID) ([]SellerProductItem, error) {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.category_id, c.name, p.title, p.slug, p.description, p.status, p.moq, p.sold_count,
		       (SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order ASC LIMIT 1),
		       p.created_at
		FROM products p
		JOIN categories c ON c.id = p.category_id
		WHERE p.store_id = $1
		ORDER BY p.created_at DESC
	`, store.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]SellerProductItem, 0)
	for rows.Next() {
		var p SellerProductItem
		if err := rows.Scan(&p.ID, &p.CategoryID, &p.Category, &p.Title, &p.Slug, &p.Description, &p.Status, &p.MOQ, &p.SoldCount, &p.Thumbnail, &p.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range list {
		vRows, err := r.db.Query(ctx, `SELECT id, sku, name, stock, image_url, is_active FROM product_variants WHERE product_id = $1 ORDER BY created_at ASC`, list[i].ID)
		if err == nil {
			for vRows.Next() {
				var v domain.ProductVariant
				if err := vRows.Scan(&v.ID, &v.SKU, &v.Name, &v.Stock, &v.ImageURL, &v.IsActive); err == nil {
					list[i].Variants = append(list[i].Variants, v)
				}
			}
			vRows.Close()
		}
		tRows, err := r.db.Query(ctx, `SELECT id, min_qty, max_qty, price FROM price_tiers WHERE product_id = $1 ORDER BY min_qty ASC`, list[i].ID)
		if err == nil {
			for tRows.Next() {
				var t domain.PriceTier
				if err := tRows.Scan(&t.ID, &t.MinQty, &t.MaxQty, &t.Price); err == nil {
					list[i].PriceTiers = append(list[i].PriceTiers, t)
				}
			}
			tRows.Close()
		}
	}
	return list, nil
}

func (r *SellerRepository) CreateProduct(ctx context.Context, userID uuid.UUID, in SellerProductInput) (uuid.UUID, error) {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if store.Status != "active" {
		return uuid.Nil, response.NewAppError(http.StatusForbidden, "ACCOUNT_SUSPENDED", "Toko Anda sedang ditangguhkan.", nil)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback(ctx)

	slug := fmt.Sprintf("%s-%04d", slugify(in.Title), rand.Intn(9000)+1000)
	status := in.Status
	if status != "draft" && status != "active" {
		status = "active"
	}

	var productID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO products (store_id, category_id, title, slug, description, status, moq)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`, store.ID, in.CategoryID, in.Title, slug, in.Description, status, in.MOQ).Scan(&productID)
	if err != nil {
		return uuid.Nil, err
	}

	if in.Thumbnail != "" {
		if _, err := tx.Exec(ctx, `INSERT INTO product_images (product_id, url, sort_order) VALUES ($1, $2, 0)`, productID, in.Thumbnail); err != nil {
			return uuid.Nil, err
		}
	}

	for _, v := range in.Variants {
		sku := v.SKU
		if sku == "" {
			sku = fmt.Sprintf("HALU-%06d", rand.Intn(900000)+100000)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO product_variants (product_id, sku, name, stock, is_active)
			VALUES ($1, $2, $3, $4, TRUE)
		`, productID, sku, v.Name, v.Stock); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return uuid.Nil, response.NewAppError(http.StatusConflict, "DUPLICATE_SKU", "SKU varian sudah digunakan produk lain.", nil)
			}
			return uuid.Nil, err
		}
	}

	for _, t := range in.PriceTiers {
		if _, err := tx.Exec(ctx, `
			INSERT INTO price_tiers (product_id, min_qty, max_qty, price)
			VALUES ($1, $2, $3, $4)
		`, productID, t.MinQty, t.MaxQty, t.Price); err != nil {
			return uuid.Nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, err
	}
	return productID, nil
}

func (r *SellerRepository) UpdateProduct(ctx context.Context, userID, productID uuid.UUID, in SellerProductInput) error {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var currentStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM products WHERE id = $1 AND store_id = $2`, productID, store.ID).Scan(&currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return response.NewAppError(http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produk toko tidak ditemukan.", nil)
	}
	if err != nil {
		return err
	}
	if currentStatus == "suspended" {
		return response.NewAppError(http.StatusForbidden, "FORBIDDEN", "Produk sedang ditangguhkan oleh admin.", nil)
	}

	status := in.Status
	if status != "draft" && status != "active" && status != "archived" {
		status = currentStatus
	}

	if _, err := tx.Exec(ctx, `
		UPDATE products SET category_id = $1, title = $2, description = $3, status = $4, moq = $5, updated_at = NOW()
		WHERE id = $6 AND store_id = $7
	`, in.CategoryID, in.Title, in.Description, status, in.MOQ, productID, store.ID); err != nil {
		return err
	}

	if in.Thumbnail != "" {
		if _, err := tx.Exec(ctx, `DELETE FROM product_images WHERE product_id = $1 AND sort_order = 0`, productID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO product_images (product_id, url, sort_order) VALUES ($1, $2, 0)`, productID, in.Thumbnail); err != nil {
			return err
		}
	}

	if len(in.PriceTiers) > 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM price_tiers WHERE product_id = $1`, productID); err != nil {
			return err
		}
		for _, t := range in.PriceTiers {
			if _, err := tx.Exec(ctx, `
				INSERT INTO price_tiers (product_id, min_qty, max_qty, price)
				VALUES ($1, $2, $3, $4)
			`, productID, t.MinQty, t.MaxQty, t.Price); err != nil {
				return err
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *SellerRepository) ArchiveProduct(ctx context.Context, userID, productID uuid.UUID) error {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return err
	}
	tag, err := r.db.Exec(ctx, `UPDATE products SET status = 'archived', updated_at = NOW() WHERE id = $1 AND store_id = $2`, productID, store.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return response.NewAppError(http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produk toko tidak ditemukan.", nil)
	}
	return nil
}

func (r *SellerRepository) AddVariant(ctx context.Context, userID, productID uuid.UUID, v SellerVariantIn) (*domain.ProductVariant, error) {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return nil, err
	}
	var exists bool
	_ = r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1 AND store_id = $2)`, productID, store.ID).Scan(&exists)
	if !exists {
		return nil, response.NewAppError(http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produk toko tidak ditemukan.", nil)
	}
	sku := v.SKU
	if sku == "" {
		sku = fmt.Sprintf("HALU-%06d", rand.Intn(900000)+100000)
	}
	var out domain.ProductVariant
	err = r.db.QueryRow(ctx, `
		INSERT INTO product_variants (product_id, sku, name, stock, is_active)
		VALUES ($1, $2, $3, $4, TRUE)
		RETURNING id, sku, name, stock, image_url, is_active
	`, productID, sku, v.Name, v.Stock).Scan(&out.ID, &out.SKU, &out.Name, &out.Stock, &out.ImageURL, &out.IsActive)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, response.NewAppError(http.StatusConflict, "DUPLICATE_SKU", "SKU varian sudah digunakan produk lain.", nil)
		}
		return nil, err
	}
	return &out, nil
}

func (r *SellerRepository) UpdateVariant(ctx context.Context, userID, variantID uuid.UUID, v SellerVariantIn) (*domain.ProductVariant, error) {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out domain.ProductVariant
	err = r.db.QueryRow(ctx, `
		UPDATE product_variants pv
		SET name = $1, stock = $2, is_active = $3, updated_at = NOW()
		FROM products p
		WHERE pv.id = $4 AND pv.product_id = p.id AND p.store_id = $5
		RETURNING pv.id, pv.sku, pv.name, pv.stock, pv.image_url, pv.is_active
	`, v.Name, v.Stock, v.IsActive, variantID, store.ID).Scan(&out.ID, &out.SKU, &out.Name, &out.Stock, &out.ImageURL, &out.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "VARIANT_NOT_FOUND", "Varian tidak ditemukan.", nil)
	}
	return &out, err
}

func (r *SellerRepository) ReplacePriceTiers(ctx context.Context, userID, productID uuid.UUID, tiers []SellerTierIn) error {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return err
	}
	var exists bool
	_ = r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1 AND store_id = $2)`, productID, store.ID).Scan(&exists)
	if !exists {
		return response.NewAppError(http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produk toko tidak ditemukan.", nil)
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM price_tiers WHERE product_id = $1`, productID); err != nil {
		return err
	}
	for _, t := range tiers {
		if _, err := tx.Exec(ctx, `INSERT INTO price_tiers (product_id, min_qty, max_qty, price) VALUES ($1, $2, $3, $4)`, productID, t.MinQty, t.MaxQty, t.Price); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *SellerRepository) ListSellerOrders(ctx context.Context, userID uuid.UUID, status string, page, perPage int) ([]domain.Order, int64, error) {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * perPage
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM orders WHERE store_id = $1 AND ($2 = '' OR status = $2)`, store.ID, status).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.order_no, o.checkout_group_id, o.user_id, u.name, o.store_id, s.name,
		       o.status, o.subtotal, o.discount, o.shipping_cost, o.total,
		       o.address_snapshot, o.shipping_method_snapshot, o.cancelled_reason, o.completed_at, o.created_at, o.updated_at
		FROM orders o
		JOIN users u ON u.id = o.user_id
		JOIN stores s ON s.id = o.store_id
		WHERE o.store_id = $1 AND ($2 = '' OR o.status = $2)
		ORDER BY o.created_at DESC
		LIMIT $3 OFFSET $4
	`, store.ID, status, perPage, offset)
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

func (r *SellerRepository) transitionOrder(ctx context.Context, userID, orderID uuid.UUID, fromStatus, toStatus, trackingMsg string) (*domain.Order, error) {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return nil, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var o domain.Order
	err = tx.QueryRow(ctx, `
		SELECT id, order_no, checkout_group_id, user_id, store_id, status, subtotal, discount, shipping_cost, total,
		       address_snapshot, shipping_method_snapshot, created_at, updated_at
		FROM orders WHERE id = $1 AND store_id = $2 FOR UPDATE
	`, orderID, store.ID).Scan(
		&o.ID, &o.OrderNo, &o.CheckoutGroupID, &o.UserID, &o.StoreID, &o.Status,
		&o.Subtotal, &o.Discount, &o.ShippingCost, &o.Total,
		&o.AddressSnapshot, &o.ShippingMethodSnapshot, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan toko tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	if o.Status != fromStatus {
		return nil, response.NewAppError(http.StatusConflict, "INVALID_ORDER_STATE", fmt.Sprintf("Transisi status tidak valid dari %s ke %s.", o.Status, toStatus), nil)
	}

	if err := tx.QueryRow(ctx, `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2 RETURNING status, updated_at`, toStatus, o.ID).
		Scan(&o.Status, &o.UpdatedAt); err != nil {
		return nil, err
	}
	o.StoreName = store.Name

	_, _ = tx.Exec(ctx, `INSERT INTO order_tracking (order_id, status, message) VALUES ($1, $2, $3)`, o.ID, toStatus, trackingMsg)
	createNotification(ctx, tx, o.UserID, fmt.Sprintf("Update Pesanan %s", o.OrderNo), trackingMsg, "order", &o.ID)

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *SellerRepository) ConfirmOrder(ctx context.Context, userID, orderID uuid.UUID) (*domain.Order, error) {
	return r.transitionOrder(ctx, userID, orderID, "pending_confirmation", "processing", "Penjual mengonfirmasi pesanan dan sedang menyiapkan paket imajinasi.")
}

func (r *SellerRepository) ShipOrder(ctx context.Context, userID, orderID uuid.UUID, note string) (*domain.Order, error) {
	if note == "" {
		note = "Paket telah diserahkan ke Kurir Merpati Turbo (Resi: HALU-" + fmt.Sprintf("%06d", rand.Intn(900000)+100000) + ")."
	}
	return r.transitionOrder(ctx, userID, orderID, "processing", "shipped", note)
}

func (r *SellerRepository) RejectOrder(ctx context.Context, userID, orderID uuid.UUID, reason string) (*domain.Order, error) {
	store, err := r.getOwnedStore(ctx, userID)
	if err != nil {
		return nil, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1 AND store_id = $2 FOR UPDATE`, orderID, store.ID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ORDER_NOT_FOUND", "Pesanan toko tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	if status != "pending_confirmation" {
		return nil, response.NewAppError(http.StatusConflict, "INVALID_ORDER_STATE", "Pesanan hanya bisa ditolak saat menunggu konfirmasi.", nil)
	}
	if reason == "" {
		reason = "Ditolak oleh penjual"
	}
	ord, err := refundOrderAtomic(ctx, tx, orderID, "refunded", reason, "Pesanan ditolak penjual. Saldo Halu dikembalikan otomatis ke pembeli.", userID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return ord, nil
}