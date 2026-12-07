package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"halumart/backend/internal/middleware"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/service"
)

type WalletHandler struct {
	svc *service.WalletService
}

func NewWalletHandler(svc *service.WalletService) *WalletHandler {
	return &WalletHandler{svc: svc}
}

func (h *WalletHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	summary, err := h.svc.GetSummary(r.Context(), userID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, summary, nil)
}

func (h *WalletHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	txType := r.URL.Query().Get("type")
	direction := r.URL.Query().Get("direction")

	items, total, err := h.svc.ListTransactions(r.Context(), userID, txType, direction, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *WalletHandler) DailyClaim(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	wtx, newBalance, err := h.svc.DailyClaim(r.Context(), userID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"transaction": wtx,
		"balance":     newBalance,
	}, nil)
}

type createTopupReq struct {
	Amount       int64  `json:"amount"`
	ChannelLabel string `json:"channel_label"`
}

func (h *WalletHandler) CreateTopup(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	idemKey := r.Header.Get("Idempotency-Key")

	var req createTopupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}

	topup, replayed, err := h.svc.CreateTopup(r.Context(), userID, req.Amount, req.ChannelLabel, idemKey)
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
	response.JSON(w, http.StatusCreated, topup, nil)
}

func (h *WalletHandler) ListTopups(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 20
	}

	items, total, err := h.svc.ListTopups(r.Context(), userID, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

type redeemVoucherReq struct {
	Code string `json:"code"`
}

func (h *WalletHandler) RedeemVoucher(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req redeemVoucherReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}

	wtx, newBalance, err := h.svc.RedeemVoucher(r.Context(), userID, req.Code)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"transaction": wtx,
		"balance":     newBalance,
	}, nil)
}

