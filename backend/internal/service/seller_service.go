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

type SellerService struct {
	repo *repository.SellerRepository
}

func NewSellerService(repo *repository.SellerRepository) *SellerService {
	return &SellerService{repo: repo}
}

func (s *SellerService) CreateStore(ctx context.Context, userID uuid.UUID, name, city, description, logoURL string) (*domain.Store, error) {
	name = strings.TrimSpace(name)
	city = strings.TrimSpace(city)
	if len(name) < 3 || len(city) < 2 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Nama toko (min 3 karakter) dan kota wajib diisi.", nil)
	}
	return s.repo.CreateStore(ctx, userID, name, city, strings.TrimSpace(description), strings.TrimSpace(logoURL))
}

func (s *SellerService) GetStore(ctx context.Context, userID uuid.UUID) (*domain.Store, error) {
	return s.repo.GetStore(ctx, userID)
}

func (s *SellerService) UpdateStore(ctx context.Context, userID uuid.UUID, name, city, description, logoURL string) (*domain.Store, error) {
	name = strings.TrimSpace(name)
	city = strings.TrimSpace(city)
	if len(name) < 3 || len(city) < 2 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Nama toko dan kota wajib diisi.", nil)
	}
	return s.repo.UpdateStore(ctx, userID, name, city, strings.TrimSpace(description), strings.TrimSpace(logoURL))
}

func (s *SellerService) ListProducts(ctx context.Context, userID uuid.UUID) ([]repository.SellerProductItem, error) {
	return s.repo.ListProducts(ctx, userID)
}

func (s *SellerService) CreateProduct(ctx context.Context, userID uuid.UUID, in repository.SellerProductInput) (uuid.UUID, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	if len(in.Title) < 3 || in.CategoryID == uuid.Nil || len(in.Variants) == 0 || len(in.PriceTiers) == 0 {
		return uuid.Nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Judul, kategori, minimal 1 varian, dan minimal 1 tier harga wajib diisi.", nil)
	}
	if in.MOQ < 1 {
		in.MOQ = 1
	}
	return s.repo.CreateProduct(ctx, userID, in)
}

func (s *SellerService) UpdateProduct(ctx context.Context, userID, productID uuid.UUID, in repository.SellerProductInput) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	if len(in.Title) < 3 || in.CategoryID == uuid.Nil {
		return response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Judul dan kategori wajib diisi.", nil)
	}
	if in.MOQ < 1 {
		in.MOQ = 1
	}
	return s.repo.UpdateProduct(ctx, userID, productID, in)
}

func (s *SellerService) ArchiveProduct(ctx context.Context, userID, productID uuid.UUID) error {
	return s.repo.ArchiveProduct(ctx, userID, productID)
}

func (s *SellerService) AddVariant(ctx context.Context, userID, productID uuid.UUID, v repository.SellerVariantIn) (*domain.ProductVariant, error) {
	if strings.TrimSpace(v.Name) == "" || v.Stock < 0 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Nama varian dan stok (>=0) wajib diisi.", nil)
	}
	return s.repo.AddVariant(ctx, userID, productID, v)
}

func (s *SellerService) UpdateVariant(ctx context.Context, userID, variantID uuid.UUID, v repository.SellerVariantIn) (*domain.ProductVariant, error) {
	if strings.TrimSpace(v.Name) == "" || v.Stock < 0 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Nama varian dan stok (>=0) wajib diisi.", nil)
	}
	return s.repo.UpdateVariant(ctx, userID, variantID, v)
}

func (s *SellerService) ReplacePriceTiers(ctx context.Context, userID, productID uuid.UUID, tiers []repository.SellerTierIn) error {
	if len(tiers) == 0 {
		return response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Minimal 1 tier harga harus disediakan.", nil)
	}
	return s.repo.ReplacePriceTiers(ctx, userID, productID, tiers)
}

func (s *SellerService) ListOrders(ctx context.Context, userID uuid.UUID, status string, page, perPage int) ([]domain.Order, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 20
	}
	return s.repo.ListSellerOrders(ctx, userID, strings.TrimSpace(status), page, perPage)
}

func (s *SellerService) ConfirmOrder(ctx context.Context, userID, orderID uuid.UUID) (*domain.Order, error) {
	return s.repo.ConfirmOrder(ctx, userID, orderID)
}

func (s *SellerService) ShipOrder(ctx context.Context, userID, orderID uuid.UUID, note string) (*domain.Order, error) {
	return s.repo.ShipOrder(ctx, userID, orderID, strings.TrimSpace(note))
}

func (s *SellerService) RejectOrder(ctx context.Context, userID, orderID uuid.UUID, reason string) (*domain.Order, error) {
	return s.repo.RejectOrder(ctx, userID, orderID, strings.TrimSpace(reason))
}