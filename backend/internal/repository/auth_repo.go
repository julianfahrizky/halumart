package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type AuthRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) GetSignupBonus(ctx context.Context) int64 {
	var raw json.RawMessage
	err := r.db.QueryRow(ctx, `SELECT value FROM settings WHERE key = 'signup_bonus_amount'`).Scan(&raw)
	if err != nil {
		return 1000000
	}
	var amount int64
	if err := json.Unmarshal(raw, &amount); err != nil || amount < 0 {
		return 1000000
	}
	return amount
}

func (r *AuthRepository) RegisterUser(ctx context.Context, name, email, passwordHash string, signupBonus int64) (*domain.User, *domain.Wallet, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	var user domain.User
	err = tx.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role, status)
		VALUES ($1, $2, $3, 'user', 'active')
		RETURNING id, name, email, password_hash, role, status, token_version, avatar_url, created_at
	`, name, email, passwordHash).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash,
		&user.Role, &user.Status, &user.TokenVersion, &user.AvatarURL, &user.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, nil, response.NewAppError(http.StatusConflict, "EMAIL_ALREADY_REGISTERED", "Email sudah terdaftar.", nil)
		}
		return nil, nil, err
	}

	var wallet domain.Wallet
	err = tx.QueryRow(ctx, `
		INSERT INTO wallets (user_id, balance)
		VALUES ($1, $2)
		RETURNING id, user_id, balance, updated_at
	`, user.ID, signupBonus).Scan(&wallet.ID, &wallet.UserID, &wallet.Balance, &wallet.UpdatedAt)
	if err != nil {
		return nil, nil, err
	}

	if signupBonus > 0 {
		idem := fmt.Sprintf("signup-bonus-%s", user.ID.String())
		note := "Bonus pendaftaran pengguna baru HaluMart"
		_, err = tx.Exec(ctx, `
			INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, note, idempotency_key, created_by)
			VALUES ($1, 'credit', 'signup_bonus', $2, $2, $3, $4, $5)
		`, wallet.ID, signupBonus, note, idem, user.ID)
		if err != nil {
			return nil, nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return &user, &wallet, nil
}

func (r *AuthRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	err := r.db.QueryRow(ctx, `
		SELECT id, name, email, password_hash, role, status, token_version, avatar_url, created_at
		FROM users WHERE LOWER(email) = LOWER($1)
	`, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash,
		&user.Role, &user.Status, &user.TokenVersion, &user.AvatarURL, &user.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau kata sandi salah.", nil)
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var user domain.User
	err := r.db.QueryRow(ctx, `
		SELECT id, name, email, password_hash, role, status, token_version, avatar_url, created_at
		FROM users WHERE id = $1
	`, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash,
		&user.Role, &user.Status, &user.TokenVersion, &user.AvatarURL, &user.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "Pengguna tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) StoreRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash, userAgent, ip string, expiresAt time.Time) error {
	var ipParam any = nil
	if ip != "" {
		ipParam = ip
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, user_agent, ip_address, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, tokenHash, userAgent, ipParam, expiresAt)
	return err
}

func (r *AuthRepository) RotateRefreshToken(ctx context.Context, oldHash, newHash, userAgent, ip string, expiresAt time.Time) (*domain.User, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var tokenID uuid.UUID
	var userID uuid.UUID
	var revokedAt *time.Time
	var oldExpires time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, revoked_at, expires_at
		FROM refresh_tokens
		WHERE token_hash = $1
		FOR UPDATE
	`, oldHash).Scan(&tokenID, &userID, &revokedAt, &oldExpires)
	if errors.Is(err, pgx.ErrNoRows) || revokedAt != nil || time.Now().After(oldExpires) {
		return nil, response.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "Refresh token tidak valid atau kedaluwarsa.", nil)
	}
	if err != nil {
		return nil, err
	}

	var user domain.User
	err = tx.QueryRow(ctx, `
		SELECT id, name, email, password_hash, role, status, token_version, avatar_url, created_at
		FROM users WHERE id = $1
	`, userID).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash,
		&user.Role, &user.Status, &user.TokenVersion, &user.AvatarURL, &user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if user.Status != "active" {
		return nil, response.NewAppError(http.StatusForbidden, "ACCOUNT_SUSPENDED", "Akun Anda sedang ditangguhkan oleh admin.", nil)
	}

	if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1`, tokenID); err != nil {
		return nil, err
	}

	var ipParam any = nil
	if ip != "" {
		ipParam = ip
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, user_agent, ip_address, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`, user.ID, newHash, userAgent, ipParam, expiresAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := r.db.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash)
	return err
}

