package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"halumart/backend/internal/middleware"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/repository"
	"halumart/backend/internal/service"
)

type SellerHandler struct {
	svc *service.SellerService
}

func NewSellerHandler(svc *service.SellerService) *SellerHandler {
	return &SellerHandler{svc: svc}
}

type storeReq struct {
	Name        string `json:"name"`
	City        string `json:"city"`
	Description string `json:"description"`
	LogoURL     string `json:"logo_url"`
}

func (h *SellerHandler) CreateStore(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req storeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	st, err := h.svc.CreateStore(r.Context(), userID, req.Name, req.City, req.Description, req.LogoURL)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, st, nil)
}

func (h *SellerHandler) GetStore(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	st, err := h.svc.GetStore(r.Context(), userID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, st, nil)
}

func (h *SellerHandler) UpdateStore(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req storeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	st, err := h.svc.UpdateStore(r.Context(), userID, req.Name, req.City, req.Description, req.LogoURL)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, st, nil)
}

func (h *SellerHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	items, err := h.svc.ListProducts(r.Context(), userID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, nil)
}

func (h *SellerHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req repository.SellerProductInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	id, err := h.svc.CreateProduct(r.Context(), userID, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"id": id}, nil)
}

func (h *SellerHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID produk tidak valid.", nil)
		return
	}
	var req repository.SellerProductInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	if err := h.svc.UpdateProduct(r.Context(), userID, productID, req); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"updated": true}, nil)
}

func (h *SellerHandler) ArchiveProduct(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID produk tidak valid.", nil)
		return
	}
	if err := h.svc.ArchiveProduct(r.Context(), userID, productID); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"archived": true}, nil)
}

func (h *SellerHandler) AddVariant(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID produk tidak valid.", nil)
		return
	}
	var req repository.SellerVariantIn
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	v, err := h.svc.AddVariant(r.Context(), userID, productID, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, v, nil)
}

func (h *SellerHandler) UpdateVariant(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	variantID, err := uuid.Parse(chi.URLParam(r, "variantId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID varian tidak valid.", nil)
		return
	}
	var req repository.SellerVariantIn
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	v, err := h.svc.UpdateVariant(r.Context(), userID, variantID, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, v, nil)
}

func (h *SellerHandler) ReplacePriceTiers(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID produk tidak valid.", nil)
		return
	}
	var req struct {
		PriceTiers []repository.SellerTierIn `json:"price_tiers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	if err := h.svc.ReplacePriceTiers(r.Context(), userID, productID, req.PriceTiers); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"updated": true}, nil)
}

func (h *SellerHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	status := r.URL.Query().Get("status")
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 20
	}
	items, total, err := h.svc.ListOrders(r.Context(), userID, status, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *SellerHandler) ConfirmOrder(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	ord, err := h.svc.ConfirmOrder(r.Context(), userID, orderID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ord, nil)
}

func (h *SellerHandler) ShipOrder(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	ord, err := h.svc.ShipOrder(r.Context(), userID, orderID, req.Note)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ord, nil)
}

func (h *SellerHandler) RejectOrder(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	ord, err := h.svc.RejectOrder(r.Context(), userID, orderID, req.Reason)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ord, nil)
}