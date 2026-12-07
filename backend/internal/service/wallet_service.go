package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/repository"
)

type WalletService struct {
	repo *repository.WalletRepository
}

func NewWalletService(repo *repository.WalletRepository) *WalletService {
	return &WalletService{repo: repo}
}

func (s *WalletService) GetSummary(ctx context.Context, userID uuid.UUID) (*repository.WalletSummary, error) {
	return s.repo.GetSummary(ctx, userID)
}

func (s *WalletService) ListTransactions(ctx context.Context, userID uuid.UUID, txType, direction string, page, perPage int) ([]domain.WalletTransaction, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return s.repo.ListTransactions(ctx, userID, txType, direction, page, perPage)
}

func (s *WalletService) DailyClaim(ctx context.Context, userID uuid.UUID) (*domain.WalletTransaction, int64, error) {
	return s.repo.DailyClaim(ctx, userID)
}

func (s *WalletService) CreateTopup(ctx context.Context, userID uuid.UUID, amount int64, channelLabel, idempotencyKey string) (*domain.TopupRequest, *repository.IdempotentResult, error) {
	if strings.TrimSpace(idempotencyKey) == "" {
		return nil, nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Header Idempotency-Key wajib disertakan.", nil)
	}
	if amount < 10000 {
		return nil, nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Minimal nominal Top Up Halu adalah 10.000.", nil)
	}
	if strings.TrimSpace(channelLabel) == "" {
		channelLabel = "VA Bank Halu Nusantara"
	}

	payloadBytes, _ := json.Marshal(map[string]any{"amount": amount, "channel_label": channelLabel})
	sum := sha256.Sum256(payloadBytes)
	reqHash := hex.EncodeToString(sum[:])

	return s.repo.CreateTopup(ctx, userID, amount, channelLabel, idempotencyKey, reqHash)
}

func (s *WalletService) ListTopups(ctx context.Context, userID uuid.UUID, page, perPage int) ([]domain.TopupRequest, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 20
	}
	return s.repo.ListTopups(ctx, userID, page, perPage)
}

func (s *WalletService) RedeemVoucher(ctx context.Context, userID uuid.UUID, code string) (*domain.WalletTransaction, int64, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, 0, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Kode voucher tidak boleh kosong.", nil)
	}
	return s.repo.RedeemWalletVoucher(ctx, userID, code)
}

