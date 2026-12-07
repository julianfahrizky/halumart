package service

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type OrderRepo interface {
	ListBuyerOrders(ctx context.Context, userID uuid.UUID, status string, page, perPage int) ([]domain.Order, int64, error)
	GetOrderDetail(ctx context.Context, orderID uuid.UUID, actorUserID uuid.UUID, isAdmin bool) (*domain.OrderDetail, error)
	CancelBuyerOrder(ctx context.Context, userID, orderID uuid.UUID, reason string) (*domain.Order, error)
	CompleteBuyerOrder(ctx context.Context, userID, orderID uuid.UUID) (*domain.Order, error)
	CreateReview(ctx context.Context, userID, orderItemID uuid.UUID, rating int, body string) (*domain.Review, error)
	ListNotifications(ctx context.Context, userID uuid.UUID, page, perPage int) ([]domain.Notification, int64, int64, error)
	MarkNotificationRead(ctx context.Context, userID, notifID uuid.UUID) error
	MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) error
}

var validOrderStatuses = map[string]struct{}{
	"pending_confirmation": {},
	"processing":           {},
	"shipped":              {},
	"in_transit":           {},
	"completed":            {},
	"cancelled":            {},
	"refunded":             {},
}

func IsValidOrderStatus(status string) bool {
	_, ok := validOrderStatuses[status]
	return ok
}

type OrderService struct {
	repo OrderRepo
}

func NewOrderService(repo OrderRepo) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) ListBuyerOrders(ctx context.Context, userID uuid.UUID, status string, page, perPage int) ([]domain.Order, int64, error) {
	status = strings.TrimSpace(status)
	if status != "" && !IsValidOrderStatus(status) {
		return nil, 0, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Status pesanan tidak valid.", nil)
	}
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 20
	}
	return s.repo.ListBuyerOrders(ctx, userID, status, page, perPage)
}

func (s *OrderService) GetOrderDetail(ctx context.Context, orderID, actorUserID uuid.UUID, isAdmin bool) (*domain.OrderDetail, error) {
	return s.repo.GetOrderDetail(ctx, orderID, actorUserID, isAdmin)
}

func (s *OrderService) CancelOrder(ctx context.Context, userID, orderID uuid.UUID, reason string) (*domain.Order, error) {
	reason = strings.TrimSpace(reason)
	if utf8.RuneCountInString(reason) > 500 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Alasan pembatalan maksimal 500 karakter.", nil)
	}
	return s.repo.CancelBuyerOrder(ctx, userID, orderID, reason)
}

func (s *OrderService) CompleteOrder(ctx context.Context, userID, orderID uuid.UUID) (*domain.Order, error) {
	return s.repo.CompleteBuyerOrder(ctx, userID, orderID)
}

func (s *OrderService) CreateReview(ctx context.Context, userID, orderItemID uuid.UUID, rating int, body string) (*domain.Review, error) {
	if orderItemID == uuid.Nil {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "ID item pesanan wajib diisi.", nil)
	}
	if rating < 1 || rating > 5 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Rating harus antara 1 sampai 5.", nil)
	}
	body = strings.TrimSpace(body)
	bodyLen := utf8.RuneCountInString(body)
	if bodyLen < 3 || bodyLen > 2000 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Isi ulasan harus antara 3 sampai 2000 karakter.", nil)
	}
	return s.repo.CreateReview(ctx, userID, orderItemID, rating, body)
}

func (s *OrderService) ListNotifications(ctx context.Context, userID uuid.UUID, page, perPage int) ([]domain.Notification, int64, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 50 {
		perPage = 20
	}
	return s.repo.ListNotifications(ctx, userID, page, perPage)
}

func (s *OrderService) MarkNotificationRead(ctx context.Context, userID, notifID uuid.UUID) error {
	return s.repo.MarkNotificationRead(ctx, userID, notifID)
}

func (s *OrderService) MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) error {
	return s.repo.MarkAllNotificationsRead(ctx, userID)
}
