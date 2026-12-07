package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type ProductFilter struct {
	Query        string
	CategorySlug string
	MaxMOQ       int
	FeaturedOnly bool
	Sort         string
	Page         int
	PerPage      int
}

type CatalogRepository struct {
	db *pgxpool.Pool
}

func NewCatalogRepository(db *pgxpool.Pool) *CatalogRepository {
	return &CatalogRepository{db: db}
}

func (r *CatalogRepository) GetPublicSettings(ctx context.Context) (*domain.PublicSettings, error) {
	rows, err := r.db.Query(ctx, `
		SELECT key, value FROM settings
		WHERE key IN ('site_name', 'disclaimer_text', 'maintenance_mode', 'topup_mode', 'daily_claim_amount', 'shipping_methods')
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := &domain.PublicSettings{
		SiteName:       "HaluMart",
		DisclaimerText: "Situs simulasi/parodi — tidak ada transaksi nyata, Saldo Halu tidak bernilai uang asli.",
		TopupMode:      "auto",
		DailyClaim:     50000,
	}

	for rows.Next() {
		var key string
		var raw json.RawMessage
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		switch key {
		case "site_name":
			_ = json.Unmarshal(raw, &res.SiteName)
		case "disclaimer_text":
			_ = json.Unmarshal(raw, &res.DisclaimerText)
		case "maintenance_mode":
			_ = json.Unmarshal(raw, &res.MaintenanceMode)
		case "topup_mode":
			_ = json.Unmarshal(raw, &res.TopupMode)
		case "daily_claim_amount":
			_ = json.Unmarshal(raw, &res.DailyClaim)
		case "shipping_methods":
			_ = json.Unmarshal(raw, &res.ShippingMethods)
		}
	}
	return res, rows.Err()
}

func (r *CatalogRepository) ListBanners(ctx context.Context) ([]domain.Banner, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, title, image_url, link_url, sort_order, active
		FROM banners
		WHERE active = TRUE
		ORDER BY sort_order ASC, created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	banners := make([]domain.Banner, 0)
	for rows.Next() {
		var b domain.Banner
		if err := rows.Scan(&b.ID, &b.Title, &b.ImageURL, &b.LinkURL, &b.SortOrder, &b.Active); err != nil {
			return nil, err
		}
		banners = append(banners, b)
	}
	return banners, rows.Err()
}

func (r *CatalogRepository) ListCategories(ctx context.Context) ([]*domain.Category, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, parent_id, name, slug, sort_order
		FROM categories
		WHERE is_active = TRUE
		ORDER BY sort_order ASC, name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byID := make(map[uuid.UUID]*domain.Category)
	all := make([]*domain.Category, 0)
	for rows.Next() {
		c := &domain.Category{}
		if err := rows.Scan(&c.ID, &c.ParentID, &c.Name, &c.Slug, &c.SortOrder); err != nil {
			return nil, err
		}
		byID[c.ID] = c
		all = append(all, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	roots := make([]*domain.Category, 0)
	for _, c := range all {
		if c.ParentID != nil {
			if parent, ok := byID[*c.ParentID]; ok {
				parent.Children = append(parent.Children, c)
				continue
			}
		}
		roots = append(roots, c)
	}
	return roots, nil
}

func (r *CatalogRepository) ListProducts(ctx context.Context, f ProductFilter) ([]domain.ProductSummary, int64, error) {
	where := []string{"p.status = 'active'", "s.status = 'active'"}
	args := []any{}
	idx := 1

	if strings.TrimSpace(f.Query) != "" {
		where = append(where, fmt.Sprintf("p.title ILIKE $%d", idx))
		args = append(args, "%"+strings.TrimSpace(f.Query)+"%")
		idx++
	}
	if strings.TrimSpace(f.CategorySlug) != "" {
		where = append(where, fmt.Sprintf("(c.slug = $%d OR pc.slug = $%d)", idx, idx))
		args = append(args, strings.TrimSpace(f.CategorySlug))
		idx++
	}
	if f.MaxMOQ > 0 {
		where = append(where, fmt.Sprintf("p.moq <= $%d", idx))
		args = append(args, f.MaxMOQ)
		idx++
	}
	if f.FeaturedOnly {
		where = append(where, "p.is_featured = TRUE")
	}

	whereSQL := strings.Join(where, " AND ")

	var total int64
	countSQL := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM products p
		JOIN stores s ON s.id = p.store_id
		JOIN categories c ON c.id = p.category_id
		LEFT JOIN categories pc ON pc.id = c.parent_id
		WHERE %s
	`, whereSQL)
	if err := r.db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderBy := "p.created_at DESC"
	switch f.Sort {
	case "bestselling":
		orderBy = "p.sold_count DESC, p.created_at DESC"
	case "cheapest":
		orderBy = "min_price ASC, p.created_at DESC"
	}

	offset := (f.Page - 1) * f.PerPage
	args = append(args, f.PerPage, offset)

	querySQL := fmt.Sprintf(`
		SELECT
			p.id, p.title, p.slug, p.moq, p.is_featured, p.rating_avg, p.rating_count, p.sold_count,
			COALESCE((SELECT MIN(pt.price) FROM price_tiers pt WHERE pt.product_id = p.id), 0) AS min_price,
			COALESCE((SELECT MAX(pt.price) FROM price_tiers pt WHERE pt.product_id = p.id), 0) AS max_price,
			(SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order ASC LIMIT 1) AS thumbnail,
			s.name, s.slug, s.city, c.name
		FROM products p
		JOIN stores s ON s.id = p.store_id
		JOIN categories c ON c.id = p.category_id
		LEFT JOIN categories pc ON pc.id = c.parent_id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, orderBy, idx, idx+1)

	rows, err := r.db.Query(ctx, querySQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.ProductSummary, 0)
	for rows.Next() {
		var p domain.ProductSummary
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Slug, &p.MOQ, &p.IsFeatured, &p.RatingAvg, &p.RatingCount, &p.SoldCount,
			&p.MinPrice, &p.MaxPrice, &p.Thumbnail, &p.StoreName, &p.StoreSlug, &p.StoreCity, &p.Category,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	return items, total, rows.Err()
}

func (r *CatalogRepository) GetProductBySlug(ctx context.Context, slug string) (*domain.ProductDetail, error) {
	var p domain.ProductDetail
	err := r.db.QueryRow(ctx, `
		SELECT
			p.id, p.title, p.slug, p.description, p.status, p.moq, p.is_featured,
			p.rating_avg, p.rating_count, p.sold_count, p.created_at,
			s.id, s.owner_id, s.name, s.slug, s.city, s.description, s.logo_url, s.status,
			c.id, c.parent_id, c.name, c.slug, c.sort_order
		FROM products p
		JOIN stores s ON s.id = p.store_id
		JOIN categories c ON c.id = p.category_id
		WHERE p.slug = $1 AND p.status = 'active' AND s.status = 'active'
	`, slug).Scan(
		&p.ID, &p.Title, &p.Slug, &p.Description, &p.Status, &p.MOQ, &p.IsFeatured,
		&p.RatingAvg, &p.RatingCount, &p.SoldCount, &p.CreatedAt,
		&p.Store.ID, &p.Store.OwnerID, &p.Store.Name, &p.Store.Slug, &p.Store.City, &p.Store.Description, &p.Store.LogoURL, &p.Store.Status,
		&p.Category.ID, &p.Category.ParentID, &p.Category.Name, &p.Category.Slug, &p.Category.SortOrder,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produk tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}

	// Images
	imgRows, err := r.db.Query(ctx, `SELECT id, url, sort_order FROM product_images WHERE product_id = $1 ORDER BY sort_order ASC`, p.ID)
	if err != nil {
		return nil, err
	}
	p.Images = make([]domain.ProductImage, 0)
	for imgRows.Next() {
		var img domain.ProductImage
		if err := imgRows.Scan(&img.ID, &img.URL, &img.SortOrder); err != nil {
			imgRows.Close()
			return nil, err
		}
		p.Images = append(p.Images, img)
	}
	imgRows.Close()

	// Variants
	varRows, err := r.db.Query(ctx, `
		SELECT id, sku, name, stock, image_url, is_active
		FROM product_variants WHERE product_id = $1 AND is_active = TRUE ORDER BY created_at ASC
	`, p.ID)
	if err != nil {
		return nil, err
	}
	p.Variants = make([]domain.ProductVariant, 0)
	for varRows.Next() {
		var v domain.ProductVariant
		if err := varRows.Scan(&v.ID, &v.SKU, &v.Name, &v.Stock, &v.ImageURL, &v.IsActive); err != nil {
			varRows.Close()
			return nil, err
		}
		p.Variants = append(p.Variants, v)
	}
	varRows.Close()

	// Price Tiers
	tierRows, err := r.db.Query(ctx, `SELECT id, min_qty, max_qty, price FROM price_tiers WHERE product_id = $1 ORDER BY min_qty ASC`, p.ID)
	if err != nil {
		return nil, err
	}
	p.PriceTiers = make([]domain.PriceTier, 0)
	for tierRows.Next() {
		var t domain.PriceTier
		if err := tierRows.Scan(&t.ID, &t.MinQty, &t.MaxQty, &t.Price); err != nil {
			tierRows.Close()
			return nil, err
		}
		p.PriceTiers = append(p.PriceTiers, t)
	}
	tierRows.Close()

	return &p, nil
}

func (r *CatalogRepository) ListProductReviews(ctx context.Context, productID uuid.UUID, page, perPage int) ([]domain.Review, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM reviews WHERE product_id = $1 AND status = 'published'`, productID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT r.id, u.name, r.rating, r.body, r.created_at
		FROM reviews r
		JOIN users u ON u.id = r.user_id
		WHERE r.product_id = $1 AND r.status = 'published'
		ORDER BY r.created_at DESC
		LIMIT $2 OFFSET $3
	`, productID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.Review, 0)
	for rows.Next() {
		var rv domain.Review
		if err := rows.Scan(&rv.ID, &rv.UserName, &rv.Rating, &rv.Body, &rv.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, rv)
	}
	return items, total, rows.Err()
}

