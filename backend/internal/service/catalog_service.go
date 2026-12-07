package service

import (
	"context"

	"github.com/google/uuid"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/repository"
)

type CatalogService struct {
	repo *repository.CatalogRepository
}

func NewCatalogService(repo *repository.CatalogRepository) *CatalogService {
	return &CatalogService{repo: repo}
}

func (s *CatalogService) GetPublicSettings(ctx context.Context) (*domain.PublicSettings, error) {
	return s.repo.GetPublicSettings(ctx)
}

func (s *CatalogService) ListBanners(ctx context.Context) ([]domain.Banner, error) {
	return s.repo.ListBanners(ctx)
}

func (s *CatalogService) ListCategories(ctx context.Context) ([]*domain.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *CatalogService) ListProducts(ctx context.Context, filter repository.ProductFilter) ([]domain.ProductSummary, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 60 {
		filter.PerPage = 20
	}
	return s.repo.ListProducts(ctx, filter)
}

func (s *CatalogService) GetProductBySlug(ctx context.Context, slug string) (*domain.ProductDetail, error) {
	return s.repo.GetProductBySlug(ctx, slug)
}

func (s *CatalogService) ListProductReviews(ctx context.Context, productID uuid.UUID, page, perPage int) ([]domain.Review, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 10
	}
	return s.repo.ListProductReviews(ctx, productID, page, perPage)
}

