package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type WalletSummary struct {
	Wallet           domain.Wallet `json:"wallet"`
	DailyClaimed     bool          `json:"daily_claimed_today"`
	DailyClaimAmount int64         `json:"daily_claim_amount"`
	DailyTopupUsed   int64         `json:"daily_topup_used"`
	DailyTopupLimit  int64         `json:"daily_topup_limit"`
	MaxWalletBalance int64         `json:"max_wallet_balance"`
	TopupMode        string        `json:"topup_mode"`
}

type WalletRepository struct {
	db  *pgxpool.Pool
	loc *time.Location
}

func NewWalletRepository(db *pgxpool.Pool) *WalletRepository {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	return &WalletRepository{db: db, loc: loc}
}

func (r *WalletRepository) todayWIBDate() string {
	return time.Now().In(r.loc).Format("2006-01-02")
}

func (r *WalletRepository) getInt64Setting(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, key string, fallback int64) int64 {
	var raw json.RawMessage
	if err := q.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, key).Scan(&raw); err != nil {
		return fallback
	}
	var val int64
	if err := json.Unmarshal(raw, &val); err != nil {
		return fallback
	}
	return val
}

func (r *WalletRepository) getStringSetting(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, key, fallback string) string {
	var raw json.RawMessage
	if err := q.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, key).Scan(&raw); err != nil {
		return fallback
	}
	var val string
	if err := json.Unmarshal(raw, &val); err != nil {
		return fallback
	}
	return val
}

func (r *WalletRepository) GetSummary(ctx context.Context, userID uuid.UUID) (*WalletSummary, error) {
	var w domain.Wallet
	err := r.db.QueryRow(ctx, `SELECT id, user_id, balance, updated_at FROM wallets WHERE user_id = $1`, userID).
		Scan(&w.ID, &w.UserID, &w.Balance, &w.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.NewAppError(http.StatusNotFound, "WALLET_NOT_FOUND", "Dompet Saldo Halu tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, err
	}

	today := r.todayWIBDate()
	var claimed bool
	_ = r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM daily_claims WHERE user_id = $1 AND claim_date = $2::date)`, userID, today).
		Scan(&claimed)

	var dailyTopupUsed int64
	_ = r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM topup_requests
		WHERE user_id = $1
		  AND status IN ('pending', 'approved')
		  AND (created_at AT TIME ZONE 'Asia/Jakarta')::date = $2::date
	`, userID, today).Scan(&dailyTopupUsed)

	return &WalletSummary{
		Wallet:           w,
		DailyClaimed:     claimed,
		DailyClaimAmount: r.getInt64Setting(ctx, r.db, "daily_claim_amount", 50000),
		DailyTopupUsed:   dailyTopupUsed,
		DailyTopupLimit:  r.getInt64Setting(ctx, r.db, "daily_topup_limit", 20000000),
		MaxWalletBalance: r.getInt64Setting(ctx, r.db, "max_wallet_balance", 100000000),
		TopupMode:        r.getStringSetting(ctx, r.db, "topup_mode", "auto"),
	}, nil
}

func (r *WalletRepository) ListTransactions(ctx context.Context, userID uuid.UUID, txType, direction string, page, perPage int) ([]domain.WalletTransaction, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM wallet_transactions wt
		JOIN wallets w ON w.id = wt.wallet_id
		WHERE w.user_id = $1
		  AND ($2 = '' OR wt.type = $2)
		  AND ($3 = '' OR wt.direction = $3)
	`, userID, txType, direction).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT wt.id, wt.wallet_id, wt.direction, wt.type, wt.amount, wt.balance_after,
		       wt.ref_type, wt.ref_id, wt.note, wt.created_at
		FROM wallet_transactions wt
		JOIN wallets w ON w.id = wt.wallet_id
		WHERE w.user_id = $1
		  AND ($2 = '' OR wt.type = $2)
		  AND ($3 = '' OR wt.direction = $3)
		ORDER BY wt.created_at DESC
		LIMIT $4 OFFSET $5
	`, userID, txType, direction, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.WalletTransaction, 0)
	for rows.Next() {
		var item domain.WalletTransaction
		if err := rows.Scan(
			&item.ID, &item.WalletID, &item.Direction, &item.Type, &item.Amount,
			&item.BalanceAfter, &item.RefType, &item.RefID, &item.Note, &item.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *WalletRepository) DailyClaim(ctx context.Context, userID uuid.UUID) (*domain.WalletTransaction, int64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	var wallet domain.Wallet
	err = tx.QueryRow(ctx, `SELECT id, user_id, balance, updated_at FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&wallet.ID, &wallet.UserID, &wallet.Balance, &wallet.UpdatedAt)
	if err != nil {
		return nil, 0, err
	}

	amount := r.getInt64Setting(ctx, tx, "daily_claim_amount", 50000)
	maxBalance := r.getInt64Setting(ctx, tx, "max_wallet_balance", 100000000)
	today := r.todayWIBDate()

	var alreadyClaimed bool
	_ = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM daily_claims WHERE user_id = $1 AND claim_date = $2::date)`, userID, today).
		Scan(&alreadyClaimed)
	if alreadyClaimed {
		return nil, 0, response.NewAppError(http.StatusConflict, "DAILY_LIMIT_EXCEEDED", "Klaim Saldo Halu harian sudah diambil hari ini (WIB).", nil)
	}

	if wallet.Balance+amount > maxBalance {
		return nil, 0, response.NewAppError(http.StatusConflict, "WALLET_MAX_BALANCE_EXCEEDED", "Klaim akan melebihi batas maksimum Saldo Halu.", map[string]any{
			"max_balance": maxBalance,
			"current":     wallet.Balance,
		})
	}

	newBalance := wallet.Balance + amount
	note := fmt.Sprintf("Klaim harian Saldo Halu (%s)", today)
	idem := fmt.Sprintf("daily-claim-%s-%s", userID.String(), today)

	var wtx domain.WalletTransaction
	err = tx.QueryRow(ctx, `
		INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, ref_type, note, idempotency_key, created_by)
		VALUES ($1, 'credit', 'daily_claim', $2, $3, 'daily_claim', $4, $5, $6)
		RETURNING id, wallet_id, direction, type, amount, balance_after, ref_type, ref_id, note, created_at
	`, wallet.ID, amount, newBalance, note, idem, userID).Scan(
		&wtx.ID, &wtx.WalletID, &wtx.Direction, &wtx.Type, &wtx.Amount,
		&wtx.BalanceAfter, &wtx.RefType, &wtx.RefID, &wtx.Note, &wtx.CreatedAt,
	)
	if err != nil {
		return nil, 0, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO daily_claims (user_id, claim_date, amount, wallet_tx_id)
		VALUES ($1, $2::date, $3, $4)
	`, userID, today, amount, wtx.ID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, 0, response.NewAppError(http.StatusConflict, "DAILY_LIMIT_EXCEEDED", "Klaim Saldo Halu harian sudah diambil hari ini.", nil)
		}
		return nil, 0, err
	}

	if _, err := tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, wallet.ID); err != nil {
		return nil, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	return &wtx, newBalance, nil
}

type IdempotentResult struct {
	Replayed bool
	Status   int
	Body     json.RawMessage
}

func (r *WalletRepository) CreateTopup(ctx context.Context, userID uuid.UUID, amount int64, channelLabel, idempotencyKey, requestHash string) (*domain.TopupRequest, *IdempotentResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Kunci wallet lebih dulu untuk menserialisasi request konkuren dari user yang sama
	var wallet domain.Wallet
	err = tx.QueryRow(ctx, `SELECT id, user_id, balance, updated_at FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&wallet.ID, &wallet.UserID, &wallet.Balance, &wallet.UpdatedAt)
	if err != nil {
		return nil, nil, err
	}

	// 2. Cek idempotency key setelah lock wallet
	var existingHash string
	var existingStatus int
	var existingBody json.RawMessage
	err = tx.QueryRow(ctx, `
		SELECT request_hash, response_status, response_body
		FROM idempotency_keys
		WHERE user_id = $1 AND endpoint = '/wallet/topups' AND idempotency_key = $2
	`, userID, idempotencyKey).Scan(&existingHash, &existingStatus, &existingBody)
	if err == nil {
		if existingHash != requestHash {
			return nil, nil, response.NewAppError(http.StatusConflict, "IDEMPOTENCY_CONFLICT", "Idempotency-Key sudah digunakan dengan payload berbeda.", nil)
		}
		return nil, &IdempotentResult{Replayed: true, Status: existingStatus, Body: existingBody}, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, err
	}

	dailyLimit := r.getInt64Setting(ctx, tx, "daily_topup_limit", 20000000)
	maxBalance := r.getInt64Setting(ctx, tx, "max_wallet_balance", 100000000)
	topupMode := r.getStringSetting(ctx, tx, "topup_mode", "auto")
	today := r.todayWIBDate()

	var usedToday int64
	_ = tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM topup_requests
		WHERE user_id = $1
		  AND status IN ('pending', 'approved')
		  AND (created_at AT TIME ZONE 'Asia/Jakarta')::date = $2::date
	`, userID, today).Scan(&usedToday)

	if usedToday+amount > dailyLimit {
		return nil, nil, response.NewAppError(http.StatusConflict, "DAILY_LIMIT_EXCEEDED", "Permintaan melebihi batas top up harian.", map[string]any{
			"daily_limit": dailyLimit,
			"used_today":  usedToday,
		})
	}
	if wallet.Balance+amount > maxBalance {
		return nil, nil, response.NewAppError(http.StatusConflict, "WALLET_MAX_BALANCE_EXCEEDED", "Top up melebihi batas maksimum Saldo Halu.", map[string]any{
			"max_balance": maxBalance,
			"current":     wallet.Balance,
		})
	}

	payCode := fmt.Sprintf("HALU-VA-%04d-%04d", rand.Intn(9000)+1000, rand.Intn(9000)+1000)
	status := "pending"
	var reviewedAt *time.Time
	if topupMode == "auto" {
		status = "approved"
		now := time.Now()
		reviewedAt = &now
	}

	var topup domain.TopupRequest
	err = tx.QueryRow(ctx, `
		INSERT INTO topup_requests (user_id, amount, status, mode, halu_payment_code, channel_label, idempotency_key, reviewed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, user_id, amount, status, mode, halu_payment_code, channel_label, note, reviewed_at, created_at
	`, userID, amount, status, topupMode, payCode, channelLabel, idempotencyKey, reviewedAt).Scan(
		&topup.ID, &topup.UserID, &topup.Amount, &topup.Status, &topup.Mode,
		&topup.HaluPaymentCode, &topup.ChannelLabel, &topup.Note, &topup.ReviewedAt, &topup.CreatedAt,
	)
	if err != nil {
		return nil, nil, err
	}

	if topupMode == "auto" {
		newBalance := wallet.Balance + amount
		note := fmt.Sprintf("Top Up Halu Instan (%s - %s)", channelLabel, payCode)
		if _, err := tx.Exec(ctx, `
			INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, ref_type, ref_id, note, idempotency_key, created_by)
			VALUES ($1, 'credit', 'topup', $2, $3, 'topup_request', $4, $5, $6, $7)
		`, wallet.ID, amount, newBalance, topup.ID, note, "topup-"+idempotencyKey, userID); err != nil {
			return nil, nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, wallet.ID); err != nil {
			return nil, nil, err
		}
	}

	respJSON, _ := json.Marshal(map[string]any{
		"success": true,
		"data":    topup,
		"meta":    nil,
		"error":   nil,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO idempotency_keys (user_id, endpoint, idempotency_key, request_hash, response_status, response_body, expires_at)
		VALUES ($1, '/wallet/topups', $2, $3, $4, $5, NOW() + INTERVAL '24 hours')
	`, userID, idempotencyKey, requestHash, http.StatusCreated, respJSON); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}
	return &topup, nil, nil
}

func (r *WalletRepository) ListTopups(ctx context.Context, userID uuid.UUID, page, perPage int) ([]domain.TopupRequest, int64, error) {
	offset := (page - 1) * perPage
	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM topup_requests WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, amount, status, mode, halu_payment_code, channel_label, note, reviewed_at, created_at
		FROM topup_requests
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domain.TopupRequest, 0)
	for rows.Next() {
		var t domain.TopupRequest
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.Amount, &t.Status, &t.Mode,
			&t.HaluPaymentCode, &t.ChannelLabel, &t.Note, &t.ReviewedAt, &t.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, t)
	}
	return items, total, rows.Err()
}

func (r *WalletRepository) RedeemWalletVoucher(ctx context.Context, userID uuid.UUID, code string) (*domain.WalletTransaction, int64, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	var wallet domain.Wallet
	if err := tx.QueryRow(ctx, `SELECT id, user_id, balance, updated_at FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&wallet.ID, &wallet.UserID, &wallet.Balance, &wallet.UpdatedAt); err != nil {
		return nil, 0, err
	}

	var voucherID uuid.UUID
	var purpose string
	var value int64
	var quota, used, perUserLimit int
	var startsAt, endsAt time.Time
	var isActive bool

	err = tx.QueryRow(ctx, `
		SELECT id, purpose, value, quota, used, per_user_limit, starts_at, ends_at, is_active
		FROM vouchers
		WHERE UPPER(code) = UPPER($1)
		FOR UPDATE
	`, code).Scan(&voucherID, &purpose, &value, &quota, &used, &perUserLimit, &startsAt, &endsAt, &isActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, response.NewAppError(http.StatusBadRequest, "INVALID_VOUCHER", "Kode voucher tidak ditemukan.", nil)
	}
	if err != nil {
		return nil, 0, err
	}

	now := time.Now()
	if !isActive || purpose != "wallet_topup" || now.Before(startsAt) || now.After(endsAt) {
		return nil, 0, response.NewAppError(http.StatusBadRequest, "INVALID_VOUCHER", "Voucher saldo tidak aktif atau sudah kedaluwarsa.", nil)
	}
	if used >= quota {
		return nil, 0, response.NewAppError(http.StatusConflict, "VOUCHER_QUOTA_EXCEEDED", "Kuota voucher ini sudah habis.", nil)
	}

	var userUsed int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM voucher_redemptions WHERE voucher_id = $1 AND user_id = $2`, voucherID, userID).
		Scan(&userUsed); err != nil {
		return nil, 0, err
	}
	if userUsed >= perUserLimit {
		return nil, 0, response.NewAppError(http.StatusConflict, "VOUCHER_QUOTA_EXCEEDED", "Anda sudah mencapai batas penukaran untuk voucher ini.", nil)
	}

	maxBalance := r.getInt64Setting(ctx, tx, "max_wallet_balance", 100000000)
	if wallet.Balance+value > maxBalance {
		return nil, 0, response.NewAppError(http.StatusConflict, "WALLET_MAX_BALANCE_EXCEEDED", "Penukaran voucher akan melebihi batas maksimum Saldo Halu.", nil)
	}

	newBalance := wallet.Balance + value
	note := fmt.Sprintf("Redeem voucher saldo %s", code)
	var wtx domain.WalletTransaction
	if err := tx.QueryRow(ctx, `
		INSERT INTO wallet_transactions (wallet_id, direction, type, amount, balance_after, ref_type, ref_id, note, created_by)
		VALUES ($1, 'credit', 'voucher_redeem', $2, $3, 'voucher', $4, $5, $6)
		RETURNING id, wallet_id, direction, type, amount, balance_after, ref_type, ref_id, note, created_at
	`, wallet.ID, value, newBalance, voucherID, note, userID).Scan(
		&wtx.ID, &wtx.WalletID, &wtx.Direction, &wtx.Type, &wtx.Amount,
		&wtx.BalanceAfter, &wtx.RefType, &wtx.RefID, &wtx.Note, &wtx.CreatedAt,
	); err != nil {
		return nil, 0, err
	}

	if _, err := tx.Exec(ctx, `UPDATE vouchers SET used = used + 1 WHERE id = $1`, voucherID); err != nil {
		return nil, 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO voucher_redemptions (voucher_id, user_id, wallet_tx_id)
		VALUES ($1, $2, $3)
	`, voucherID, userID, wtx.ID); err != nil {
		return nil, 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE wallets SET balance = $1, updated_at = NOW() WHERE id = $2`, newBalance, wallet.ID); err != nil {
		return nil, 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	return &wtx, newBalance, nil
}
