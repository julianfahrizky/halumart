package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"halumart/backend/internal/domain"
	"halumart/backend/internal/middleware"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type AdminHandler struct {
	svc *service.AdminService
}

func NewAdminHandler(svc *service.AdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

func parsePageParams(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return page, perPage
}

func (h *AdminHandler) GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.GetDashboardStats(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, st, nil)
}

func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePageParams(r)
	q := r.URL.Query().Get("q")
	items, total, err := h.svc.ListUsers(r.Context(), q, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *AdminHandler) SuspendUser(w http.ResponseWriter, r *http.Request) {
	h.setUserStatus(w, r, "suspended")
}

func (h *AdminHandler) ActivateUser(w http.ResponseWriter, r *http.Request) {
	h.setUserStatus(w, r, "active")
}

func (h *AdminHandler) setUserStatus(w http.ResponseWriter, r *http.Request, status string) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	targetID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pengguna tidak valid.", nil)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := h.svc.SetUserStatus(r.Context(), adminID, targetID, status, req.Reason, clientIP(r)); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": status}, nil)
}

func (h *AdminHandler) ResetUserPassword(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	targetID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pengguna tidak valid.", nil)
		return
	}
	var req struct {
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	if err := h.svc.ResetUserPassword(r.Context(), adminID, targetID, req.NewPassword, clientIP(r)); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"reset": true}, nil)
}

func (h *AdminHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	targetID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pengguna tidak valid.", nil)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	res, err := h.svc.DeleteUser(r.Context(), adminID, targetID, req.Reason, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res, nil)
}

func (h *AdminHandler) ListStores(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePageParams(r)
	items, total, err := h.svc.ListStores(r.Context(), page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *AdminHandler) SuspendStore(w http.ResponseWriter, r *http.Request) {
	h.setStoreStatus(w, r, "suspended")
}

func (h *AdminHandler) ActivateStore(w http.ResponseWriter, r *http.Request) {
	h.setStoreStatus(w, r, "active")
}

func (h *AdminHandler) setStoreStatus(w http.ResponseWriter, r *http.Request, status string) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	storeID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID toko tidak valid.", nil)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := h.svc.SetStoreStatus(r.Context(), adminID, storeID, status, req.Reason, clientIP(r)); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": status}, nil)
}

func (h *AdminHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePageParams(r)
	items, total, err := h.svc.ListProducts(r.Context(), page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *AdminHandler) ModerateProduct(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	productID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID produk tidak valid.", nil)
		return
	}
	var req struct {
		Status     string `json:"status"`
		IsFeatured *bool  `json:"is_featured"`
		Reason     string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	if err := h.svc.ModerateProduct(r.Context(), adminID, productID, req.Status, req.IsFeatured, req.Reason, clientIP(r)); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"updated": true}, nil)
}

func (h *AdminHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	var req struct {
		ParentID  *uuid.UUID `json:"parent_id"`
		Name      string     `json:"name"`
		SortOrder int        `json:"sort_order"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	cat, err := h.svc.CreateCategory(r.Context(), adminID, req.ParentID, req.Name, req.SortOrder, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, cat, nil)
}

func (h *AdminHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	catID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID kategori tidak valid.", nil)
		return
	}
	var req struct {
		Name      string `json:"name"`
		SortOrder int    `json:"sort_order"`
		IsActive  bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	cat, err := h.svc.UpdateCategory(r.Context(), adminID, catID, req.Name, req.SortOrder, req.IsActive, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, cat, nil)
}

func (h *AdminHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	catID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID kategori tidak valid.", nil)
		return
	}
	if err := h.svc.DeleteCategory(r.Context(), catID); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true}, nil)
}

func (h *AdminHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePageParams(r)
	status := r.URL.Query().Get("status")
	items, total, err := h.svc.ListOrders(r.Context(), status, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *AdminHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	ord, err := h.svc.UpdateOrderStatus(r.Context(), adminID, orderID, req.Status, req.Note, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ord, nil)
}

func (h *AdminHandler) RefundOrder(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	ord, err := h.svc.RefundOrder(r.Context(), adminID, orderID, req.Reason, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ord, nil)
}

func (h *AdminHandler) ListTopups(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePageParams(r)
	status := r.URL.Query().Get("status")
	items, total, err := h.svc.ListTopups(r.Context(), status, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *AdminHandler) ApproveTopup(w http.ResponseWriter, r *http.Request) {
	h.reviewTopup(w, r, true)
}

func (h *AdminHandler) RejectTopup(w http.ResponseWriter, r *http.Request) {
	h.reviewTopup(w, r, false)
}

func (h *AdminHandler) reviewTopup(w http.ResponseWriter, r *http.Request, approve bool) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	topupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID topup tidak valid.", nil)
		return
	}
	var req struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	topup, err := h.svc.ReviewTopup(r.Context(), adminID, topupID, approve, req.Note, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, topup, nil)
}

func (h *AdminHandler) AdjustWallet(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	targetID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pengguna tidak valid.", nil)
		return
	}
	var req struct {
		Direction string `json:"direction"`
		Amount    int64  `json:"amount"`
		Reason    string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	wtx, bal, err := h.svc.AdjustWallet(r.Context(), adminID, targetID, req.Direction, req.Amount, req.Reason, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"transaction": wtx, "balance": bal}, nil)
}

func (h *AdminHandler) ListLedger(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePageParams(r)
	items, total, err := h.svc.ListLedger(r.Context(), page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *AdminHandler) ReconcileLedger(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.ReconcileLedger(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, res, nil)
}

func (h *AdminHandler) ListVouchers(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListVouchers(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, nil)
}

func (h *AdminHandler) CreateVoucher(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	var req struct {
		Code         string     `json:"code"`
		Purpose      string     `json:"purpose"`
		DiscountType string     `json:"discount_type"`
		Value        int64      `json:"value"`
		MaxDiscount  *int64     `json:"max_discount"`
		MinSpend     int64      `json:"min_spend"`
		Quota        int        `json:"quota"`
		PerUserLimit int        `json:"per_user_limit"`
		StartsAt     *time.Time `json:"starts_at"`
		EndsAt       *time.Time `json:"ends_at"`
		IsActive     bool       `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	v := domain.Voucher{
		Code:         req.Code,
		Purpose:      req.Purpose,
		DiscountType: req.DiscountType,
		Value:        req.Value,
		MaxDiscount:  req.MaxDiscount,
		MinSpend:     req.MinSpend,
		Quota:        req.Quota,
		PerUserLimit: req.PerUserLimit,
		IsActive:     req.IsActive,
	}
	if req.StartsAt != nil {
		v.StartsAt = *req.StartsAt
	}
	if req.EndsAt != nil {
		v.EndsAt = *req.EndsAt
	}
	out, err := h.svc.CreateVoucher(r.Context(), adminID, v, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, out, nil)
}

func (h *AdminHandler) UpdateVoucher(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID voucher tidak valid.", nil)
		return
	}
	var req struct {
		Quota        int  `json:"quota"`
		PerUserLimit int  `json:"per_user_limit"`
		IsActive     bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	out, err := h.svc.UpdateVoucher(r.Context(), id, req.Quota, req.PerUserLimit, req.IsActive)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, out, nil)
}

func (h *AdminHandler) DeleteVoucher(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID voucher tidak valid.", nil)
		return
	}
	if err := h.svc.DeleteVoucher(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true}, nil)
}

func (h *AdminHandler) ListBanners(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListBanners(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, nil)
}

func (h *AdminHandler) CreateBanner(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title     string  `json:"title"`
		ImageURL  string  `json:"image_url"`
		LinkURL   *string `json:"link_url"`
		SortOrder int     `json:"sort_order"`
		Active    bool    `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	out, err := h.svc.CreateBanner(r.Context(), domain.Banner{
		Title: req.Title, ImageURL: req.ImageURL, LinkURL: req.LinkURL, SortOrder: req.SortOrder,
	}, req.Active)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, out, nil)
}

func (h *AdminHandler) UpdateBanner(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID banner tidak valid.", nil)
		return
	}
	var req struct {
		Title     string  `json:"title"`
		ImageURL  string  `json:"image_url"`
		LinkURL   *string `json:"link_url"`
		SortOrder int     `json:"sort_order"`
		Active    bool    `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	out, err := h.svc.UpdateBanner(r.Context(), id, domain.Banner{
		Title: req.Title, ImageURL: req.ImageURL, LinkURL: req.LinkURL, SortOrder: req.SortOrder,
	}, req.Active)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, out, nil)
}

func (h *AdminHandler) DeleteBanner(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID banner tidak valid.", nil)
		return
	}
	if err := h.svc.DeleteBanner(r.Context(), id); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"deleted": true}, nil)
}

func (h *AdminHandler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePageParams(r)
	items, total, err := h.svc.ListAuditLogs(r.Context(), page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *AdminHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.GetSettings(r.Context())
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, st, nil)
}

func (h *AdminHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	adminID, _ := middleware.UserIDFromContext(r.Context())
	var updates map[string]any
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	st, err := h.svc.UpdateSettings(r.Context(), adminID, updates, clientIP(r))
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, st, nil)
}
