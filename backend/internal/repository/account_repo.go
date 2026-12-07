package repository

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type AccountRepository struct {
	db *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) UpdateProfile(ctx context.Context, userID uuid.UUID, name string, avatarURL *string) (*domain.User, error) {
	var u domain.User
	err := r.db.QueryRow(ctx, `
		UPDATE users
		SET name = $1, avatar_url = COALESCE($2, avatar_url), updated_at = NOW()
		WHERE id = $3
		RETURNING id, name, email, role, status, avatar_url, created_at
	`, name, avatarURL, userID).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Status, &u.AvatarURL, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "Pengguna tidak ditemukan.", nil)
	}
	return &u, err
}

func (r *AccountRepository) ListAddresses(ctx context.Context, userID uuid.UUID) ([]domain.Address, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, label, recipient, phone, city, address_text, is_default, created_at
		FROM addresses
		WHERE user_id = $1
		ORDER BY is_default DESC, created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.Address, 0)
	for rows.Next() {
		var a domain.Address
		if err := rows.Scan(&a.ID, &a.UserID, &a.Label, &a.Recipient, &a.Phone, &a.City, &a.AddressText, &a.IsDefault, &a.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *AccountRepository) CreateAddress(ctx context.Context, a domain.Address) (*domain.Address, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if a.IsDefault {
		_, _ = tx.Exec(ctx, `UPDATE addresses SET is_default = FALSE WHERE user_id = $1`, a.UserID)
	}

	var out domain.Address
	err = tx.QueryRow(ctx, `
		INSERT INTO addresses (user_id, label, recipient, phone, city, address_text, is_default)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, user_id, label, recipient, phone, city, address_text, is_default, created_at
	`, a.UserID, a.Label, a.Recipient, a.Phone, a.City, a.AddressText, a.IsDefault).Scan(
		&out.ID, &out.UserID, &out.Label, &out.Recipient, &out.Phone, &out.City, &out.AddressText, &out.IsDefault, &out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *AccountRepository) UpdateAddress(ctx context.Context, a domain.Address) (*domain.Address, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if a.IsDefault {
		_, _ = tx.Exec(ctx, `UPDATE addresses SET is_default = FALSE WHERE user_id = $1`, a.UserID)
	}

	var out domain.Address
	err = tx.QueryRow(ctx, `
		UPDATE addresses
		SET label = $1, recipient = $2, phone = $3, city = $4, address_text = $5, is_default = $6, updated_at = NOW()
		WHERE id = $7 AND user_id = $8
		RETURNING id, user_id, label, recipient, phone, city, address_text, is_default, created_at
	`, a.Label, a.Recipient, a.Phone, a.City, a.AddressText, a.IsDefault, a.ID, a.UserID).Scan(
		&out.ID, &out.UserID, &out.Label, &out.Recipient, &out.Phone, &out.City, &out.AddressText, &out.IsDefault, &out.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "ADDRESS_NOT_FOUND", "Alamat tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *AccountRepository) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM addresses WHERE id = $1 AND user_id = $2`, addressID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return response.NewAppError(http.StatusNotFound, "ADDRESS_NOT_FOUND", "Alamat tidak ditemukan.", nil)
	}
	return nil
}

func (r *AccountRepository) ListWishlist(ctx context.Context, userID uuid.UUID) ([]domain.ProductSummary, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			p.id, p.title, p.slug, p.moq, p.is_featured, p.rating_avg, p.rating_count, p.sold_count,
			COALESCE((SELECT MIN(pt.price) FROM price_tiers pt WHERE pt.product_id = p.id), 0),
			COALESCE((SELECT MAX(pt.price) FROM price_tiers pt WHERE pt.product_id = p.id), 0),
			(SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order ASC LIMIT 1),
			s.name, s.slug, s.city, c.name
		FROM wishlists w
		JOIN products p ON p.id = w.product_id
		JOIN stores s ON s.id = p.store_id
		JOIN categories c ON c.id = p.category_id
		WHERE w.user_id = $1 AND p.status = 'active' AND s.status = 'active'
		ORDER BY w.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.ProductSummary, 0)
	for rows.Next() {
		var p domain.ProductSummary
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Slug, &p.MOQ, &p.IsFeatured, &p.RatingAvg, &p.RatingCount, &p.SoldCount,
			&p.MinPrice, &p.MaxPrice, &p.Thumbnail, &p.StoreName, &p.StoreSlug, &p.StoreCity, &p.Category,
		); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *AccountRepository) AddWishlist(ctx context.Context, userID, productID uuid.UUID) error {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM products WHERE id = $1 AND status = 'active')`, productID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return response.NewAppError(http.StatusNotFound, "PRODUCT_NOT_FOUND", "Produk tidak ditemukan.", nil)
	}
	_, err := r.db.Exec(ctx, `INSERT INTO wishlists (user_id, product_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, productID)
	return err
}

func (r *AccountRepository) RemoveWishlist(ctx context.Context, userID, productID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM wishlists WHERE user_id = $1 AND product_id = $2`, userID, productID)
	return err
}
