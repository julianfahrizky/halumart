package repository

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type CartCheckoutRepository struct {
	db *pgxpool.Pool
}

func NewCartCheckoutRepository(db *pgxpool.Pool) *CartCheckoutRepository {
	return &CartCheckoutRepository{db: db}
}

type rawCartRow struct {
	itemID        uuid.UUID
	variantID     uuid.UUID
	qty           int
	selected      bool
	variantName   string
	sku           string
	stock         int
	variantActive bool
	productID     uuid.UUID
	productSlug   string
	title         string
	productStatus string
	moq           int
	thumbnail     *string
	storeID       uuid.UUID
	storeOwnerID  uuid.UUID
	storeName     string
	storeSlug     string
	storeCity     string
	storeStatus   string
}

func (r *CartCheckoutRepository) loadCartRows(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, userID uuid.UUID, selectedOnly bool) ([]rawCartRow, error) {
	filter := ""
	if selectedOnly {
		filter = "AND ci.selected = TRUE"
	}
	rows, err := q.Query(ctx, fmt.Sprintf(`
		SELECT
			ci.id, ci.variant_id, ci.qty, ci.selected,
			pv.name, pv.sku, pv.stock, pv.is_active,
			p.id, p.slug, p.title, p.status, p.moq,
			(SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order ASC LIMIT 1),
			s.id, s.owner_id, s.name, s.slug, s.city, s.status
		FROM cart_items ci
		JOIN carts c ON c.id = ci.cart_id
		JOIN product_variants pv ON pv.id = ci.variant_id
		JOIN products p ON p.id = pv.product_id
		JOIN stores s ON s.id = p.store_id
		WHERE c.user_id = $1 %s
		ORDER BY s.name ASC, ci.created_at ASC
	`, filter), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []rawCartRow
	for rows.Next() {
		var row rawCartRow
		if err := rows.Scan(
			&row.itemID, &row.variantID, &row.qty, &row.selected,
			&row.variantName, &row.sku, &row.stock, &row.variantActive,
			&row.productID, &row.productSlug, &row.title, &row.productStatus, &row.moq, &row.thumbnail,
			&row.storeID, &row.storeOwnerID, &row.storeName, &row.storeSlug, &row.storeCity, &row.storeStatus,
		); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *CartCheckoutRepository) GetCart(ctx context.Context, userID uuid.UUID) (*domain.CartResponse, error) {
	rows, err := r.loadCartRows(ctx, r.db, userID, false)
	if err != nil {
		return nil, err
	}

	groupMap := make(map[uuid.UUID]*domain.CartStoreGroup)
	groupOrder := make([]uuid.UUID, 0)
	var selectedSubtotal int64
	totalItems := 0

	for _, row := range rows {
		unitPrice, err := resolveTierPrice(ctx, r.db, row.productID, row.qty)
		if err != nil {
			return nil, err
		}
		subtotal := unitPrice * int64(row.qty)

		var issue *string
		isAvail := true
		switch {
		case row.storeOwnerID == userID:
			msg := "Tidak dapat membeli dari toko sendiri"
			issue = &msg
			isAvail = false
		case row.storeStatus != "active" || row.productStatus != "active" || !row.variantActive:
			msg := "Produk atau toko sedang tidak aktif"
			issue = &msg
			isAvail = false
		case row.qty < row.moq:
			msg := fmt.Sprintf("Minimal pemesanan (MOQ) adalah %d pcs", row.moq)
			issue = &msg
			isAvail = false
		case row.stock < row.qty:
			msg := fmt.Sprintf("Stok tersisa %d pcs", row.stock)
			issue = &msg
			isAvail = false
		}

		grp, ok := groupMap[row.storeID]
		if !ok {
			grp = &domain.CartStoreGroup{
				StoreID:     row.storeID,
				StoreName:   row.storeName,
				StoreSlug:   row.storeSlug,
				StoreCity:   row.storeCity,
				IsSelfOwned: row.storeOwnerID == userID,
				Items:       make([]domain.CartItemDetail, 0),
			}
			groupMap[row.storeID] = grp
			groupOrder = append(groupOrder, row.storeID)
		}

		grp.Items = append(grp.Items, domain.CartItemDetail{
			ID:          row.itemID,
			ProductID:   row.productID,
			ProductSlug: row.productSlug,
			Title:       row.title,
			VariantID:   row.variantID,
			VariantName: row.variantName,
			SKU:         row.sku,
			Thumbnail:   row.thumbnail,
			Qty:         row.qty,
			MOQ:         row.moq,
			Stock:       row.stock,
			UnitPrice:   unitPrice,
			Subtotal:    subtotal,
			Selected:    row.selected,
			IsAvailable: isAvail,
			Issue:       issue,
		})
		if row.selected {
			grp.Subtotal += subtotal
			selectedSubtotal += subtotal
		}
		totalItems++
	}

	stores := make([]domain.CartStoreGroup, 0, len(groupOrder))
	for _, sid := range groupOrder {
		stores = append(stores, *groupMap[sid])
	}

	return &domain.CartResponse{
		Stores:           stores,
		SelectedSubtotal: selectedSubtotal,
		TotalItems:       totalItems,
	}, nil
}

func (r *CartCheckoutRepository) AddCartItem(ctx context.Context, userID, variantID uuid.UUID, qty int) (*domain.CartResponse, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var productID, ownerID uuid.UUID
	var stock, moq int
	var pStatus, sStatus string
	var vActive bool
	err = tx.QueryRow(ctx, `
		SELECT pv.product_id, pv.stock, pv.is_active, p.status, p.moq, s.owner_id, s.status
		FROM product_variants pv
		JOIN products p ON p.id = pv.product_id
		JOIN stores s ON s.id = p.store_id
		WHERE pv.id = $1
	`, variantID).Scan(&productID, &stock, &vActive, &pStatus, &moq, &ownerID, &sStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "VARIANT_NOT_FOUND", "Varian produk tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}

	if ownerID == userID {
		return nil, response.NewAppError(http.StatusForbidden, "SELF_PURCHASE_FORBIDDEN", "Penjual dilarang membeli produk dari tokonya sendiri.", nil)
	}
	if sStatus != "active" || pStatus != "active" || !vActive {
		return nil, response.NewAppError(http.StatusBadRequest, "PRODUCT_UNAVAILABLE", "Produk sedang tidak tersedia.", nil)
	}

	var cartID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO carts (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE SET updated_at = NOW()
		RETURNING id
	`, userID).Scan(&cartID)
	if err != nil {
		return nil, err
	}

	var existingQty int
	err = tx.QueryRow(ctx, `SELECT qty FROM cart_items WHERE cart_id = $1 AND variant_id = $2`, cartID, variantID).Scan(&existingQty)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	newQty := existingQty + qty
	if newQty < moq {
		return nil, response.NewAppError(http.StatusBadRequest, "MOQ_NOT_MET", fmt.Sprintf("Minimal pemesanan (MOQ) untuk produk ini adalah %d pcs.", moq), map[string]any{"moq": moq})
	}
	if newQty > stock {
		return nil, response.NewAppError(http.StatusConflict, "OUT_OF_STOCK", fmt.Sprintf("Stok varian tidak mencukupi (tersedia %d pcs).", stock), map[string]any{"available": stock})
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO cart_items (cart_id, variant_id, qty, selected)
		VALUES ($1, $2, $3, TRUE)
		ON CONFLICT (cart_id, variant_id)
		DO UPDATE SET qty = $3, selected = TRUE, updated_at = NOW()
	`, cartID, variantID, newQty)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetCart(ctx, userID)
}

func (r *CartCheckoutRepository) UpdateCartItem(ctx context.Context, userID, itemID uuid.UUID, qty *int, selected *bool) (*domain.CartResponse, error) {
	var currentQty int
	var stock, moq int
	err := r.db.QueryRow(ctx, `
		SELECT ci.qty, pv.stock, p.moq
		FROM cart_items ci
		JOIN carts c ON c.id = ci.cart_id
		JOIN product_variants pv ON pv.id = ci.variant_id
		JOIN products p ON p.id = pv.product_id
		WHERE ci.id = $1 AND c.user_id = $2
	`, itemID, userID).Scan(&currentQty, &stock, &moq)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "CART_ITEM_NOT_FOUND", "Item keranjang tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}

	nextQty := currentQty
	if qty != nil {
		nextQty = *qty
		if nextQty < moq {
			return nil, response.NewAppError(http.StatusBadRequest, "MOQ_NOT_MET", fmt.Sprintf("Minimal pemesanan (MOQ) adalah %d pcs.", moq), map[string]any{"moq": moq})
		}
		if nextQty > stock {
			return nil, response.NewAppError(http.StatusConflict, "OUT_OF_STOCK", fmt.Sprintf("Stok varian tersisa %d pcs.", stock), map[string]any{"available": stock})
		}
	}

	_, err = r.db.Exec(ctx, `
		UPDATE cart_items
		SET qty = $1,
		    selected = COALESCE($2, selected),
		    updated_at = NOW()
		WHERE id = $3
	`, nextQty, selected, itemID)
	if err != nil {
		return nil, err
	}
	return r.GetCart(ctx, userID)
}

func (r *CartCheckoutRepository) DeleteCartItem(ctx context.Context, userID, itemID uuid.UUID) (*domain.CartResponse, error) {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM cart_items ci
		USING carts c
		WHERE ci.cart_id = c.id AND ci.id = $1 AND c.user_id = $2
	`, itemID, userID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, response.NewAppError(http.StatusNotFound, "CART_ITEM_NOT_FOUND", "Item keranjang tidak ditemukan.", nil)
	}
	return r.GetCart(ctx, userID)
}

func calculateDiscount(discountType string, value int64, maxDiscount *int64, subtotal int64) int64 {
	var disc int64
	if discountType == "fixed" {
		disc = value
	} else {
		disc = (subtotal * value) / 100
		if maxDiscount != nil && disc > *maxDiscount {
			disc = *maxDiscount
		}
	}
	if disc > subtotal {
		disc = subtotal
	}
	return disc
}

func (r *CartCheckoutRepository) PreviewCheckout(ctx context.Context, userID uuid.UUID, req domain.CheckoutRequest) (*domain.CheckoutPreviewResponse, error) {
	var addr domain.Address
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, label, recipient, phone, city, address_text, is_default, created_at
		FROM addresses WHERE id = $1 AND user_id = $2
	`, req.AddressID, userID).Scan(&addr.ID, &addr.UserID, &addr.Label, &addr.Recipient, &addr.Phone, &addr.City, &addr.AddressText, &addr.IsDefault, &addr.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Alamat pengiriman tidak valid.", nil)
	}
	if err != nil {
		return nil, err
	}

	rows, err := r.loadCartRows(ctx, r.db, userID, true)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Tidak ada item keranjang yang dipilih untuk checkout.", nil)
	}

	storeInputs := make(map[uuid.UUID]domain.CheckoutStoreInput)
	for _, s := range req.Stores {
		storeInputs[s.StoreID] = s
	}
	shippingMap := getShippingMethodsMap(ctx, r.db)

	groupMap := make(map[uuid.UUID]*domain.CheckoutPreviewStore)
	groupOrder := make([]uuid.UUID, 0)

	for _, row := range rows {
		if row.storeOwnerID == userID {
			return nil, response.NewAppError(http.StatusForbidden, "SELF_PURCHASE_FORBIDDEN", "Penjual dilarang membeli produk dari tokonya sendiri.", nil)
		}
		if row.storeStatus != "active" || row.productStatus != "active" || !row.variantActive {
			return nil, response.NewAppError(http.StatusBadRequest, "PRODUCT_UNAVAILABLE", fmt.Sprintf("Produk '%s' sedang tidak tersedia.", row.title), nil)
		}
		if row.qty < row.moq {
			return nil, response.NewAppError(http.StatusBadRequest, "MOQ_NOT_MET", fmt.Sprintf("Kuantitas '%s' minimal %d pcs.", row.title, row.moq), nil)
		}
		if row.stock < row.qty {
			return nil, response.NewAppError(http.StatusConflict, "OUT_OF_STOCK", fmt.Sprintf("Stok '%s (%s)' tidak mencukupi (tersedia %d).", row.title, row.variantName, row.stock), nil)
		}

		unitPrice, err := resolveTierPrice(ctx, r.db, row.productID, row.qty)
		if err != nil {
			return nil, err
		}
		sub := unitPrice * int64(row.qty)

		grp, ok := groupMap[row.storeID]
		if !ok {
			in := storeInputs[row.storeID]
			shipMethod, okShip := shippingMap[in.ShippingMethodCode]
			if !okShip {
				for _, m := range shippingMap {
					shipMethod = m
					okShip = true
					break
				}
			}
			if !okShip {
				shipMethod = domain.ShippingMethod{Code: "merpati_turbo", Name: "Kurir Merpati Turbo", ETA: "1-2 Hari Halu", Cost: 15000}
			}
			grp = &domain.CheckoutPreviewStore{
				StoreID:        row.storeID,
				StoreName:      row.storeName,
				ShippingMethod: shipMethod,
				VoucherCode:    strings.TrimSpace(in.VoucherCode),
				ShippingCost:   shipMethod.Cost,
				Items:          make([]domain.CartItemDetail, 0),
			}
			groupMap[row.storeID] = grp
			groupOrder = append(groupOrder, row.storeID)
		}

		grp.Subtotal += sub
		grp.Items = append(grp.Items, domain.CartItemDetail{
			ID:          row.itemID,
			ProductID:   row.productID,
			ProductSlug: row.productSlug,
			Title:       row.title,
			VariantID:   row.variantID,
			VariantName: row.variantName,
			SKU:         row.sku,
			Thumbnail:   row.thumbnail,
			Qty:         row.qty,
			MOQ:         row.moq,
			Stock:       row.stock,
			UnitPrice:   unitPrice,
			Subtotal:    sub,
			Selected:    true,
			IsAvailable: true,
		})
	}

	var grandSub, grandDisc, grandShip, grandTotal int64
	stores := make([]domain.CheckoutPreviewStore, 0, len(groupOrder))
	for _, sid := range groupOrder {
		grp := groupMap[sid]
		if grp.VoucherCode != "" {
			var vID uuid.UUID
			var purpose, dType string
			var val, minSpend int64
			var maxDisc *int64
			var quota, used, perUserLimit int
			var startsAt, endsAt time.Time
			var isActive bool
			err := r.db.QueryRow(ctx, `
				SELECT id, purpose, discount_type, value, max_discount, min_spend, quota, used, per_user_limit, starts_at, ends_at, is_active
				FROM vouchers WHERE UPPER(code) = UPPER($1)
			`, grp.VoucherCode).Scan(&vID, &purpose, &dType, &val, &maxDisc, &minSpend, &quota, &used, &perUserLimit, &startsAt, &endsAt, &isActive)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, response.NewAppError(http.StatusBadRequest, "INVALID_VOUCHER", "Kode voucher diskon tidak ditemukan.", nil)
			}
			if err != nil {
				return nil, err
			}
			now := time.Now()
			if !isActive || purpose != "checkout_discount" || now.Before(startsAt) || now.After(endsAt) {
				return nil, response.NewAppError(http.StatusBadRequest, "INVALID_VOUCHER", "Voucher diskon tidak aktif atau sudah kedaluwarsa.", nil)
			}
			if grp.Subtotal < minSpend {
				return nil, response.NewAppError(http.StatusBadRequest, "INVALID_VOUCHER", fmt.Sprintf("Minimal belanja untuk voucher ini adalah Rp Halu %d.", minSpend), nil)
			}
			if used >= quota {
				return nil, response.NewAppError(http.StatusConflict, "VOUCHER_QUOTA_EXCEEDED", "Kuota voucher diskon sudah habis.", nil)
			}
			var userUsed int
			_ = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM voucher_redemptions WHERE voucher_id = $1 AND user_id = $2`, vID, userID).Scan(&userUsed)
			if userUsed >= perUserLimit {
				return nil, response.NewAppError(http.StatusConflict, "VOUCHER_QUOTA_EXCEEDED", "Batas pemakaian voucher per akun sudah tercapai.", nil)
			}
			grp.Discount = calculateDiscount(dType, val, maxDisc, grp.Subtotal)
		}

		grp.Total = grp.Subtotal - grp.Discount + grp.ShippingCost
		grandSub += grp.Subtotal
		grandDisc += grp.Discount
		grandShip += grp.ShippingCost
		grandTotal += grp.Total
		stores = append(stores, *grp)
	}

	var balance int64
	_ = r.db.QueryRow(ctx, `SELECT balance FROM wallets WHERE user_id = $1`, userID).Scan(&balance)
	sufficient := balance >= grandTotal
	var shortfall int64
	if !sufficient {
		shortfall = grandTotal - balance
	}

	return &domain.CheckoutPreviewResponse{
		Address:       addr,
		Stores:        stores,
		GrandSubtotal: grandSub,
		GrandDiscount: grandDisc,
		GrandShipping: grandShip,
		GrandTotal:    grandTotal,
		WalletBalance: balance,
		Sufficient:    sufficient,
		Shortfall:     shortfall,
	}, nil
}

func (r *CartCheckoutRepository) ExecuteCheckout(ctx context.Context, userID uuid.UUID, req domain.CheckoutRequest, idempotencyKey, reqHash string) (*domain.CheckoutResult, *IdempotentResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Kunci wallet & verifikasi user aktif
	var wallet domain.Wallet
	if err := tx.QueryRow(ctx, `SELECT id, user_id, balance, updated_at FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&wallet.ID, &wallet.UserID, &wallet.Balance, &wallet.UpdatedAt); err != nil {
		return nil, nil, err
	}

	var uStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM users WHERE id = $1`, userID).Scan(&uStatus); err != nil {
		return nil, nil, err
	}
	if uStatus != "active" {
		return nil, nil, response.NewAppError(http.StatusForbidden, "ACCOUNT_SUSPENDED", "Akun Anda sedang ditangguhkan oleh admin.", nil)
	}

	// 2. Cek idempotency
	if replayed, err := checkIdempotency(ctx, tx, userID, "/checkout", idempotencyKey, reqHash); err != nil {
		return nil, nil, err
	} else if replayed != nil {
		return nil, replayed, nil
	}

	// 3. Validasi alamat milik user
	var addr domain.Address
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, label, recipient, phone, city, address_text, is_default, created_at
		FROM addresses WHERE id = $1 AND user_id = $2
	`, req.AddressID, userID).Scan(&addr.ID, &addr.UserID, &addr.Label, &addr.Recipient, &addr.Phone, &addr.City, &addr.AddressText, &addr.IsDefault, &addr.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Alamat pengiriman tidak valid.", nil)
	}
	if err != nil {
		return nil, nil, err
	}

	// 4. Ambil item terpilih lalu kunci product_variants terurut ID ASC (anti-deadlock)
	rows, err := r.loadCartRows(ctx, tx, userID, true)
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Tidak ada item keranjang yang dipilih untuk checkout.", nil)
	}

	variantIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		variantIDs = append(variantIDs, row.variantID)
	}
	sort.Slice(variantIDs, func(i, j int) bool { return variantIDs[i].String() < variantIDs[j].String() })

	lockedStock := make(map[uuid.UUID]int)
	lockRows, err := tx.Query(ctx, `
		SELECT id, stock FROM product_variants WHERE id = ANY($1) ORDER BY id ASC FOR UPDATE
	`, variantIDs)
	if err != nil {
		return nil, nil, err
	}
	for lockRows.Next() {
		var vid uuid.UUID
		var st int
		if err := lockRows.Scan(&vid, &st); err != nil {
			lockRows.Close()
			return nil, nil, err
		}
		lockedStock[vid] = st
	}
	lockRows.Close()

	storeInputs := make(map[uuid.UUID]domain.CheckoutStoreInput)
	for _, s := range req.Stores {
		storeInputs[s.StoreID] = s
	}
	shippingMap := getShippingMethodsMap(ctx, tx)

	type storeOrderBuild struct {
		storeID        uuid.UUID
		storeOwnerID   uuid.UUID
		storeName      string
		storeSlug      string
		shippingMethod domain.ShippingMethod
		voucherCode    string
		voucherID      *uuid.UUID
		subtotal       int64
		discount       int64
		total          int64
		items          []rawCartRow
		unitPrices     map[uuid.UUID]int64
	}
	groupMap := make(map[uuid.UUID]*storeOrderBuild)
	groupOrder := make([]uuid.UUID, 0)

	for _, row := range rows {
		curStock := lockedStock[row.variantID]
		if row.storeOwnerID == userID {
			return nil, nil, response.NewAppError(http.StatusForbidden, "SELF_PURCHASE_FORBIDDEN", "Penjual dilarang membeli produk dari tokonya sendiri.", nil)
		}
		if row.storeStatus != "active" || row.productStatus != "active" || !row.variantActive {
			return nil, nil, response.NewAppError(http.StatusBadRequest, "PRODUCT_UNAVAILABLE", fmt.Sprintf("Produk '%s' sedang tidak tersedia.", row.title), nil)
		}
		if row.qty < row.moq {
			return nil, nil, response.NewAppError(http.StatusBadRequest, "MOQ_NOT_MET", fmt.Sprintf("Kuantitas '%s' minimal %d pcs.", row.title, row.moq), nil)
		}
		if curStock < row.qty {
			return nil, nil, response.NewAppError(http.StatusConflict, "OUT_OF_STOCK", fmt.Sprintf("Stok '%s (%s)' tidak mencukupi (tersedia %d).", row.title, row.variantName, curStock), nil)
		}

		unitPrice, err := resolveTierPrice(ctx, tx, row.productID, row.qty)
		if err != nil {
			return nil, nil, err
		}

		grp, ok := groupMap[row.storeID]
		if !ok {
			in := storeInputs[row.storeID]
			shipMethod, okShip := shippingMap[in.ShippingMethodCode]
			if !okShip {
				for _, m := range shippingMap {
					shipMethod = m
					okShip = true
					break
				}
			}
			if !okShip {
				shipMethod = domain.ShippingMethod{Code: "merpati_turbo", Name: "Kurir Merpati Turbo", ETA: "1-2 Hari Halu", Cost: 15000}
			}
			grp = &storeOrderBuild{
				storeID:        row.storeID,
				storeOwnerID:   row.storeOwnerID,
				storeName:      row.storeName,
				storeSlug:      row.storeSlug,
				shippingMethod: shipMethod,
				voucherCode:    strings.TrimSpace(in.VoucherCode),
				unitPrices:     make(map[uuid.UUID]int64),
			}
			groupMap[row.storeID] = grp
			groupOrder = append(groupOrder, row.storeID)
		}
		grp.unitPrices[row.variantID] = unitPrice
		grp.subtotal += unitPrice * int64(row.qty)
		grp.items = append(grp.items, row)
	}

	var grandTotal int64
	for _, sid := range groupOrder {
		grp := groupMap[sid]
		if grp.voucherCode != "" {
			var vID uuid.UUID
			var purpose, dType string
			var val, minSpend int64
			var maxDisc *int64
			var quota, used, perUserLimit int
			var startsAt, endsAt time.Time
			var isActive bool
			err := tx.QueryRow(ctx, `
				SELECT id, purpose, discount_type, value, max_discount, min_spend, quota, used, per_user_limit, starts_at, ends_at, is_active
				FROM vouchers WHERE UPPER(code) = UPPER($1) FOR UPDATE
			`, grp.voucherCode).Scan(&vID, &purpose, &dType, &val, &maxDisc, &minSpend, &quota, &used, &perUserLimit, &startsAt, &endsAt, &isActive)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, nil, response.NewAppError(http.StatusBadRequest, "INVALID_VOUCHER", "Kode voucher diskon tidak ditemukan.", nil)
			}
			if err != nil {
				return nil, nil, err
			}
			now := time.Now()
			if !isActive || purpose != "checkout_discount" || now.Before(startsAt) || now.After(endsAt) {
				return nil, nil, response.NewAppError(http.StatusBadRequest, "INVALID_VOUCHER", "Voucher diskon tidak aktif atau sudah kedaluwarsa.", nil)
			}
			if grp.subtotal < minSpend {
				return nil, nil, response.NewAppError(http.StatusBadRequest, "INVALID_VOUCHER", fmt.Sprintf("Minimal belanja untuk voucher ini adalah Rp Halu %d.", minSpend), nil)
			}
			if used >= quota {
				return nil, nil, response.NewAppError(http.StatusConflict, "VOUCHER_QUOTA_EXCEEDED", "Kuota voucher diskon sudah habis.", nil)
			}
			var userUsed int
			_ = tx.QueryRow(ctx, `SELECT COUNT(*) FROM voucher_redemptions WHERE voucher_id = $1 AND user_id = $2`, vID, userID).Scan(&userUsed)
			if userUsed >= perUserLimit {
				return nil, nil, response.NewAppError(http.StatusConflict, "VOUCHER_QUOTA_EXCEEDED", "Batas pemakaian voucher per akun sudah tercapai.", nil)
			}
			if _, err := tx.Exec(ctx, `UPDATE vouchers SET used = used + 1 WHERE id = $1`, vID); err != nil {
				return nil, nil, err
			}
			grp.voucherID = &vID
			grp.discount = calculateDiscount(dType, val, maxDisc, grp.subtotal)
		}
		grp.total = grp.subtotal - grp.discount + grp.shippingMethod.Cost
		grandTotal += grp.total
	}

	if wallet.Balance < grandTotal {
		return nil, nil, response.NewAppError(http.StatusConflict, "INSUFFICIENT_HALU_BALANCE", "Saldo Halu tidak mencukupi untuk menyelesaikan checkout.", map[string]any{
			"required":  grandTotal,
			"available": wallet.Balance,
			"shortfall": grandTotal - wallet.Balance,
		})
	}

	// 5. Kurangi stok varian
	for _, row := range rows {
		if _, err := tx.Exec(ctx, `UPDATE product_variants SET stock = stock - $1, updated_at = NOW() WHERE id = $2`, row.qty, row.variantID); err != nil {
			return nil, nil, err
		}
	}

	// 6. Catat mutasi debit di wallet_transactions & update balance
	balanceAfter := wallet.Balance - grandTotal
	var walletTxID uuid.UUID
	txNote := fmt.Sprintf("Pembayaran checkout multi-toko (%d toko)", len(groupOrder))
	err = tx.QueryRow(ctx, `
		INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, ref_type, note, idempotency_key, created_by)
		VALUES ($1, 'debit', 'purchase', $2, $3, 'checkout_group', $4, $5, $6)
		RETURNING id
	`, wallet.ID, grandTotal, balanceAfter, txNote, "checkout-"+idempotencyKey, userID).Scan(&walletTxID)
	if err != nil {
		return nil, nil, err
	}

	if _, err := tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, balanceAfter, wallet.ID); err != nil {
		return nil, nil, err
	}

	var checkoutGroupID uuid.UUID
	if err := tx.QueryRow(ctx, `
		INSERT INTO checkout_groups (user_id, total_amount, wallet_tx_id, idempotency_key)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, userID, grandTotal, walletTxID, idempotencyKey).Scan(&checkoutGroupID); err != nil {
		return nil, nil, err
	}

	_, _ = tx.Exec(ctx, `UPDATE wallet_transactions SET ref_id = $1 WHERE id = $2`, checkoutGroupID, walletTxID)

	addrSnapshot := map[string]any{
		"label":        addr.Label,
		"recipient":    addr.Recipient,
		"phone":        addr.Phone,
		"city":         addr.City,
		"address_text": addr.AddressText,
	}

	orders := make([]domain.Order, 0, len(groupOrder))
	for _, sid := range groupOrder {
		grp := groupMap[sid]
		shipSnapshot := map[string]any{
			"code": grp.shippingMethod.Code,
			"name": grp.shippingMethod.Name,
			"eta":  grp.shippingMethod.ETA,
			"cost": grp.shippingMethod.Cost,
		}
		orderNo := fmt.Sprintf("HM-%s-%04d", time.Now().Format("20060102"), rand.Intn(9000)+1000)

		var ord domain.Order
		err := tx.QueryRow(ctx, `
			INSERT INTO orders (order_no, checkout_group_id, user_id, store_id, voucher_id, status, subtotal, discount, shipping_cost, total, address_snapshot, shipping_method_snapshot)
			VALUES ($1, $2, $3, $4, $5, 'pending_confirmation', $6, $7, $8, $9, $10, $11)
			RETURNING id, order_no, checkout_group_id, user_id, store_id, status, subtotal, discount, shipping_cost, total, address_snapshot, shipping_method_snapshot, created_at, updated_at
		`, orderNo, checkoutGroupID, userID, grp.storeID, grp.voucherID, grp.subtotal, grp.discount, grp.shippingMethod.Cost, grp.total, addrSnapshot, shipSnapshot).Scan(
			&ord.ID, &ord.OrderNo, &ord.CheckoutGroupID, &ord.UserID, &ord.StoreID, &ord.Status,
			&ord.Subtotal, &ord.Discount, &ord.ShippingCost, &ord.Total,
			&ord.AddressSnapshot, &ord.ShippingMethodSnapshot, &ord.CreatedAt, &ord.UpdatedAt,
		)
		if err != nil {
			return nil, nil, err
		}
		ord.StoreName = grp.storeName
		ord.StoreSlug = grp.storeSlug

		for _, item := range grp.items {
			up := grp.unitPrices[item.variantID]
			if _, err := tx.Exec(ctx, `
				INSERT INTO order_items (order_id, product_id, variant_id, title_snapshot, variant_name_snapshot, unit_price, qty, subtotal)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			`, ord.ID, item.productID, item.variantID, item.title, item.variantName, up, item.qty, up*int64(item.qty)); err != nil {
				return nil, nil, err
			}
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO order_tracking (order_id, status, message)
			VALUES ($1, 'pending_confirmation', 'Pesanan diterima sistem HaluMart dan menunggu konfirmasi dari toko penjual.')
		`, ord.ID); err != nil {
			return nil, nil, err
		}

		if grp.voucherID != nil {
			if _, err := tx.Exec(ctx, `
				INSERT INTO voucher_redemptions (voucher_id, user_id, order_id, wallet_tx_id)
				VALUES ($1, $2, $3, $4)
			`, *grp.voucherID, userID, ord.ID, walletTxID); err != nil {
				return nil, nil, err
			}
		}

		createNotification(ctx, tx, userID, "Checkout Berhasil ("+ord.OrderNo+")", fmt.Sprintf("Pesanan ke %s menunggu konfirmasi penjual.", grp.storeName), "order", &ord.ID)
		createNotification(ctx, tx, grp.storeOwnerID, "Pesanan Masuk Baru ("+ord.OrderNo+")", fmt.Sprintf("Ada pesanan baru senilai Rp Halu %d di toko %s.", ord.Total, grp.storeName), "seller_order", &ord.ID)
		orders = append(orders, ord)
	}

	// 7. Hapus item keranjang yang sudah di-checkout
	if _, err := tx.Exec(ctx, `
		DELETE FROM cart_items ci
		USING carts c
		WHERE ci.cart_id = c.id AND c.user_id = $1 AND ci.selected = TRUE
	`, userID); err != nil {
		return nil, nil, err
	}

	result := &domain.CheckoutResult{
		CheckoutGroupID: checkoutGroupID,
		TotalAmount:     grandTotal,
		BalanceAfter:    balanceAfter,
		Orders:          orders,
	}

	if err := saveIdempotency(ctx, tx, userID, "/checkout", idempotencyKey, reqHash, http.StatusCreated, result); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return result, nil, nil
}
