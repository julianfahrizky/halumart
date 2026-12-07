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

type CartCheckoutService struct {
	repo *repository.CartCheckoutRepository
}

func NewCartCheckoutService(repo *repository.CartCheckoutRepository) *CartCheckoutService {
	return &CartCheckoutService{repo: repo}
}

func (s *CartCheckoutService) GetCart(ctx context.Context, userID uuid.UUID) (*domain.CartResponse, error) {
	return s.repo.GetCart(ctx, userID)
}

func (s *CartCheckoutService) AddCartItem(ctx context.Context, userID, variantID uuid.UUID, qty int) (*domain.CartResponse, error) {
	if qty < 1 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Kuantitas minimal 1.", nil)
	}
	return s.repo.AddCartItem(ctx, userID, variantID, qty)
}

func (s *CartCheckoutService) UpdateCartItem(ctx context.Context, userID, itemID uuid.UUID, qty *int, selected *bool) (*domain.CartResponse, error) {
	if qty != nil && *qty < 1 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Kuantitas minimal 1.", nil)
	}
	return s.repo.UpdateCartItem(ctx, userID, itemID, qty, selected)
}

func (s *CartCheckoutService) DeleteCartItem(ctx context.Context, userID, itemID uuid.UUID) (*domain.CartResponse, error) {
	return s.repo.DeleteCartItem(ctx, userID, itemID)
}

func (s *CartCheckoutService) PreviewCheckout(ctx context.Context, userID uuid.UUID, req domain.CheckoutRequest) (*domain.CheckoutPreviewResponse, error) {
	if req.AddressID == uuid.Nil {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Pilih alamat pengiriman terlebih dahulu.", nil)
	}
	return s.repo.PreviewCheckout(ctx, userID, req)
}

func (s *CartCheckoutService) ExecuteCheckout(ctx context.Context, userID uuid.UUID, req domain.CheckoutRequest, idempotencyKey string) (*domain.CheckoutResult, *repository.IdempotentResult, error) {
	if strings.TrimSpace(idempotencyKey) == "" {
		return nil, nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Header Idempotency-Key wajib disertakan.", nil)
	}
	if req.AddressID == uuid.Nil {
		return nil, nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Pilih alamat pengiriman terlebih dahulu.", nil)
	}
	rawBytes, _ := json.Marshal(req)
	sum := sha256.Sum256(rawBytes)
	reqHash := hex.EncodeToString(sum[:])

	return s.repo.ExecuteCheckout(ctx, userID, req, idempotencyKey, reqHash)
}
