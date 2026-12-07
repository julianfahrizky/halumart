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

type AccountHandler struct {
	svc *service.AccountService
}

func NewAccountHandler(svc *service.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

type updateMeReq struct {
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
}

func (h *AccountHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req updateMeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	user, err := h.svc.UpdateProfile(r.Context(), userID, req.Name, req.AvatarURL)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, user, nil)
}

func (h *AccountHandler) ListAddresses(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	list, err := h.svc.ListAddresses(r.Context(), userID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, list, nil)
}

type addressReq struct {
	Label       string `json:"label"`
	Recipient   string `json:"recipient"`
	Phone       string `json:"phone"`
	City        string `json:"city"`
	AddressText string `json:"address_text"`
	IsDefault   bool   `json:"is_default"`
}

func (h *AccountHandler) CreateAddress(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req addressReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	addr, err := h.svc.CreateAddress(r.Context(), domain.Address{
		UserID:      userID,
		Label:       req.Label,
		Recipient:   req.Recipient,
		Phone:       req.Phone,
		City:        req.City,
		AddressText: req.AddressText,
		IsDefault:   req.IsDefault,
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, addr, nil)
}

func (h *AccountHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	addrID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID alamat tidak valid.", nil)
		return
	}
	var req addressReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	addr, err := h.svc.UpdateAddress(r.Context(), domain.Address{
		ID:          addrID,
		UserID:      userID,
		Label:       req.Label,
		Recipient:   req.Recipient,
		Phone:       req.Phone,
		City:        req.City,
		AddressText: req.AddressText,
		IsDefault:   req.IsDefault,
	})
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, addr, nil)
}

func (h *AccountHandler) DeleteAddress(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	addrID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID alamat tidak valid.", nil)
		return
	}
	if err := h.svc.DeleteAddress(r.Context(), userID, addrID); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true}, nil)
}

func (h *AccountHandler) ListWishlist(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	items, err := h.svc.ListWishlist(r.Context(), userID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, nil)
}

func (h *AccountHandler) AddWishlist(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	productID, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID produk tidak valid.", nil)
		return
	}
	if err := h.svc.AddWishlist(r.Context(), userID, productID); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, map[string]bool{"wishlisted": true}, nil)
}

func (h *AccountHandler) RemoveWishlist(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	productID, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID produk tidak valid.", nil)
		return
	}
	if err := h.svc.RemoveWishlist(r.Context(), userID, productID); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"wishlisted": false}, nil)
}
