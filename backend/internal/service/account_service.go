package service

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/repository"
)

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) UpdateProfile(ctx context.Context, userID uuid.UUID, name string, avatarURL *string) (*domain.User, error) {
	name = strings.TrimSpace(name)
	if len(name) < 2 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Nama minimal 2 karakter.", nil)
	}
	return s.repo.UpdateProfile(ctx, userID, name, avatarURL)
}

func (s *AccountService) ListAddresses(ctx context.Context, userID uuid.UUID) ([]domain.Address, error) {
	return s.repo.ListAddresses(ctx, userID)
}

func (s *AccountService) CreateAddress(ctx context.Context, a domain.Address) (*domain.Address, error) {
	a.Label = strings.TrimSpace(a.Label)
	if a.Label == "" {
		a.Label = "Rumah Halu"
	}
	a.Recipient = strings.TrimSpace(a.Recipient)
	a.Phone = strings.TrimSpace(a.Phone)
	a.City = strings.TrimSpace(a.City)
	a.AddressText = strings.TrimSpace(a.AddressText)
	if a.Recipient == "" || a.Phone == "" || a.City == "" || a.AddressText == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Penerima, telepon, kota, dan alamat lengkap wajib diisi.", nil)
	}
	return s.repo.CreateAddress(ctx, a)
}

func (s *AccountService) UpdateAddress(ctx context.Context, a domain.Address) (*domain.Address, error) {
	a.Label = strings.TrimSpace(a.Label)
	if a.Label == "" {
		a.Label = "Rumah Halu"
	}
	a.Recipient = strings.TrimSpace(a.Recipient)
	a.Phone = strings.TrimSpace(a.Phone)
	a.City = strings.TrimSpace(a.City)
	a.AddressText = strings.TrimSpace(a.AddressText)
	if a.Recipient == "" || a.Phone == "" || a.City == "" || a.AddressText == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Penerima, telepon, kota, dan alamat lengkap wajib diisi.", nil)
	}
	return s.repo.UpdateAddress(ctx, a)
}

func (s *AccountService) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	return s.repo.DeleteAddress(ctx, userID, addressID)
}

func (s *AccountService) ListWishlist(ctx context.Context, userID uuid.UUID) ([]domain.ProductSummary, error) {
	return s.repo.ListWishlist(ctx, userID)
}

func (s *AccountService) AddWishlist(ctx context.Context, userID, productID uuid.UUID) error {
	return s.repo.AddWishlist(ctx, userID, productID)
}

func (s *AccountService) RemoveWishlist(ctx context.Context, userID, productID uuid.UUID) error {
	return s.repo.RemoveWishlist(ctx, userID, productID)
}
