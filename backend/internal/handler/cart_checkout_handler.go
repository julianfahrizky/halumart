package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/middleware"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/service"
)

type CartCheckoutHandler struct {
	svc *service.CartCheckoutService
}

func NewCartCheckoutHandler(svc *service.CartCheckoutService) *CartCheckoutHandler {
	return &CartCheckoutHandler{svc: svc}
}

func (h *CartCheckoutHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	cart, err := h.svc.GetCart(r.Context(), userID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, cart, nil)
}

type addCartItemReq struct {
	VariantID uuid.UUID `json:"variant_id"`
	Qty       int       `json:"qty"`
}

func (h *CartCheckoutHandler) AddCartItem(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req addCartItemReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	cart, err := h.svc.AddCartItem(r.Context(), userID, req.VariantID, req.Qty)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, cart, nil)
}

type updateCartItemReq struct {
	Qty      *int  `json:"qty"`
	Selected *bool `json:"selected"`
}

func (h *CartCheckoutHandler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID item keranjang tidak valid.", nil)
		return
	}
	var req updateCartItemReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	cart, err := h.svc.UpdateCartItem(r.Context(), userID, itemID, req.Qty, req.Selected)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, cart, nil)
}

func (h *CartCheckoutHandler) DeleteCartItem(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID item keranjang tidak valid.", nil)
		return
	}
	cart, err := h.svc.DeleteCartItem(r.Context(), userID, itemID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, cart, nil)
}

func (h *CartCheckoutHandler) PreviewCheckout(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req domain.CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	preview, err := h.svc.PreviewCheckout(r.Context(), userID, req)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, preview, nil)
}

func (h *CartCheckoutHandler) ExecuteCheckout(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	idemKey := r.Header.Get("Idempotency-Key")
	var req domain.CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	res, replayed, err := h.svc.ExecuteCheckout(r.Context(), userID, req, idemKey)
	if err != nil {
		response.FromError(w, err)
		return
	}
	if replayed != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(replayed.Status)
		_, _ = w.Write(replayed.Body)
		return
	}
	response.JSON(w, http.StatusCreated, res, nil)
}
