package handler

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"halumart/backend/internal/middleware"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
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

	items, total, err := h.svc.ListBuyerOrders(r.Context(), userID, status, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, items, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *OrderHandler) GetOrderDetail(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	role, _ := r.Context().Value(middleware.CtxRole).(string)
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	detail, err := h.svc.GetOrderDetail(r.Context(), orderID, userID, role == "super_admin")
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, detail, nil)
}

func (h *OrderHandler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	role, _ := r.Context().Value(middleware.CtxRole).(string)
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	detail, err := h.svc.GetOrderDetail(r.Context(), orderID, userID, role == "super_admin")
	if err != nil {
		response.FromError(w, err)
		return
	}

	if r.URL.Query().Get("format") == "html" || strings.Contains(r.Header.Get("Accept"), "text/html") {
		var rows strings.Builder
		for _, it := range detail.Items {
			rows.WriteString(fmt.Sprintf(
				`<tr><td>%s (%s)</td><td style="text-align:right">%d</td><td style="text-align:right">Rp Halu %d</td><td style="text-align:right">Rp Halu %d</td></tr>`,
				html.EscapeString(it.TitleSnapshot), html.EscapeString(it.VariantNameSnapshot), it.Qty, it.UnitPrice, it.Subtotal,
			))
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `<!doctype html><html lang="id"><head><meta charset="utf-8"><meta name="robots" content="noindex,nofollow"><title>Invoice %s</title><style>body{font-family:sans-serif;max-width:760px;margin:24px auto;padding:24px;position:relative}.wm{position:fixed;inset:0;display:flex;align-items:center;justify-content:center;font-size:48px;font-weight:900;color:rgba(239,68,68,.12);transform:rotate(-25deg);pointer-events:none}table{width:100%%;border-collapse:collapse;margin-top:16px}th,td{border-bottom:1px solid #e2e8f0;padding:8px 4px;font-size:14px}</style></head><body><div class="wm"></div><h1>Invoice HaluMart #%s</h1><p><strong>Toko:</strong> %s · <strong>Status:</strong> %s</p><table><thead><tr><th align="left">Produk</th><th align="right">Qty</th><th align="right">Harga</th><th align="right">Subtotal</th></tr></thead><tbody>%s</tbody></table><p style="text-align:right;margin-top:16px">Ongkir: Rp Halu %d · Diskon: -Rp Halu %d<br><strong>Total: Rp Halu %d</strong></p></body></html>`,
			html.EscapeString(detail.Order.OrderNo),
			html.EscapeString(detail.Order.OrderNo),
			html.EscapeString(detail.Order.StoreName),
			html.EscapeString(detail.Order.Status),
			rows.String(),
			detail.Order.ShippingCost,
			detail.Order.Discount,
			detail.Order.Total,
		)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"watermark": "SIMULASI — BUKAN TRANSAKSI NYATA",
		"order":     detail.Order,
		"items":     detail.Items,
	}, nil)
}

type cancelOrderReq struct {
	Reason string `json:"reason"`
}

func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	var req cancelOrderReq
	_ = json.NewDecoder(r.Body).Decode(&req)
	ord, err := h.svc.CancelOrder(r.Context(), userID, orderID, req.Reason)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ord, nil)
}

func (h *OrderHandler) CompleteOrder(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID pesanan tidak valid.", nil)
		return
	}
	ord, err := h.svc.CompleteOrder(r.Context(), userID, orderID)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, ord, nil)
}

type createReviewReq struct {
	OrderItemID uuid.UUID `json:"order_item_id"`
	Rating      int       `json:"rating"`
	Body        string    `json:"body"`
}

func (h *OrderHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	var req createReviewReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Body JSON tidak valid.", nil)
		return
	}
	rev, err := h.svc.CreateReview(r.Context(), userID, req.OrderItemID, req.Rating, req.Body)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, rev, nil)
}

func (h *OrderHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 20
	}
	items, total, unread, err := h.svc.ListNotifications(r.Context(), userID, page, perPage)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"items":        items,
		"unread_count": unread,
	}, &response.Meta{Page: page, PerPage: perPage, Total: total})
}

func (h *OrderHandler) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	notifID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "VALIDATION_ERROR", "ID notifikasi tidak valid.", nil)
		return
	}
	if err := h.svc.MarkNotificationRead(r.Context(), userID, notifID); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"read": true}, nil)
}

func (h *OrderHandler) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	if err := h.svc.MarkAllNotificationsRead(r.Context(), userID); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"read_all": true}, nil)
}
