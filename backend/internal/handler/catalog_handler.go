package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/repository"
	"halumart/backend/internal/service"
)

type CatalogHandler struct {
	svc *service.CatalogService
}

func NewCatalogHandler(svc *service.CatalogService) *CatalogHandler {
	return &CatalogHandler{svc: svc}
}

func (h *CatalogHandler) GetPublicSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := h.svc.GetPublicSettings(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, settings, nil)
}

func (h *CatalogHandler) ListBanners(w http.ResponseWriter, r *http.Request) {
	banners, err := h.svc.ListBanners(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, banners, nil)
}

func (h *CatalogHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.svc.ListCategories(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, cats, nil)
}

func (h *CatalogHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	maxMOQ, _ := strconv.Atoi(q.Get("max_moq"))
	featured := q.Get("featured") == "true"

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 60 {
		perPage = 20
	}

	items, total, err := h.svc.ListProducts(r.Context(), repository.ProductFilter{
		Query:        q.Get("q"),
		CategorySlug: q.Get("category"),
		MaxMOQ:       maxMOQ,
		FeaturedOnly: featured,
		Sort:         q.Get("sort"),
		Page:         page,
		PerPage:      perPage,
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *CatalogHandler) GetProductBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	product, err := h.svc.GetProductBySlug(r.Context(), slug)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, product, nil)
}

func (h *CatalogHandler) ListProductReviews(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	productID, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID produk tidak valid.", nil)
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 10
	}

	items, total, err := h.svc.ListProductReviews(r.Context(), productID, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

