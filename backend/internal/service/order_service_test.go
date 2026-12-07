package service

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/response"
)

type mockOrderRepo struct {
	listBuyerOrdersFn          func(ctx context.Context, userID uuid.UUID, status string, page, perPage int) ([]domain.Order, int64, error)
	getOrderDetailFn           func(ctx context.Context, orderID, actorUserID uuid.UUID, isAdmin bool) (*domain.OrderDetail, error)
	cancelBuyerOrderFn         func(ctx context.Context, userID, orderID uuid.UUID, reason string) (*domain.Order, error)
	completeBuyerOrderFn       func(ctx context.Context, userID, orderID uuid.UUID) (*domain.Order, error)
	createReviewFn             func(ctx context.Context, userID, orderItemID uuid.UUID, rating int, body string) (*domain.Review, error)
	listNotificationsFn        func(ctx context.Context, userID uuid.UUID, page, perPage int) ([]domain.Notification, int64, int64, error)
	markNotificationReadFn     func(ctx context.Context, userID, notifID uuid.UUID) error
	markAllNotificationsReadFn func(ctx context.Context, userID uuid.UUID) error
}

func (m *mockOrderRepo) ListBuyerOrders(ctx context.Context, userID uuid.UUID, status string, page, perPage int) ([]domain.Order, int64, error) {
	if m.listBuyerOrdersFn != nil {
		return m.listBuyerOrdersFn(ctx, userID, status, page, perPage)
	}
	return nil, 0, nil
}

func (m *mockOrderRepo) GetOrderDetail(ctx context.Context, orderID, actorUserID uuid.UUID, isAdmin bool) (*domain.OrderDetail, error) {
	if m.getOrderDetailFn != nil {
		return m.getOrderDetailFn(ctx, orderID, actorUserID, isAdmin)
	}
	return nil, nil
}

func (m *mockOrderRepo) CancelBuyerOrder(ctx context.Context, userID, orderID uuid.UUID, reason string) (*domain.Order, error) {
	if m.cancelBuyerOrderFn != nil {
		return m.cancelBuyerOrderFn(ctx, userID, orderID, reason)
	}
	return nil, nil
}

func (m *mockOrderRepo) CompleteBuyerOrder(ctx context.Context, userID, orderID uuid.UUID) (*domain.Order, error) {
	if m.completeBuyerOrderFn != nil {
		return m.completeBuyerOrderFn(ctx, userID, orderID)
	}
	return nil, nil
}

func (m *mockOrderRepo) CreateReview(ctx context.Context, userID, orderItemID uuid.UUID, rating int, body string) (*domain.Review, error) {
	if m.createReviewFn != nil {
		return m.createReviewFn(ctx, userID, orderItemID, rating, body)
	}
	return nil, nil
}

func (m *mockOrderRepo) ListNotifications(ctx context.Context, userID uuid.UUID, page, perPage int) ([]domain.Notification, int64, int64, error) {
	if m.listNotificationsFn != nil {
		return m.listNotificationsFn(ctx, userID, page, perPage)
	}
	return nil, 0, 0, nil
}

func (m *mockOrderRepo) MarkNotificationRead(ctx context.Context, userID, notifID uuid.UUID) error {
	if m.markNotificationReadFn != nil {
		return m.markNotificationReadFn(ctx, userID, notifID)
	}
	return nil
}

func (m *mockOrderRepo) MarkAllNotificationsRead(ctx context.Context, userID uuid.UUID) error {
	if m.markAllNotificationsReadFn != nil {
		return m.markAllNotificationsReadFn(ctx, userID)
	}
	return nil
}

func TestOrderService_ListBuyerOrders_ValidationAndDefaults(t *testing.T) {
	var gotPage, gotPerPage int
	var gotStatus string
	svc := NewOrderService(&mockOrderRepo{
		listBuyerOrdersFn: func(_ context.Context, _ uuid.UUID, status string, page, perPage int) ([]domain.Order, int64, error) {
			gotStatus = status
			gotPage = page
			gotPerPage = perPage
			return []domain.Order{}, 0, nil
		},
	})

	if _, _, err := svc.ListBuyerOrders(context.Background(), uuid.New(), "invalid_status", 1, 10); err == nil {
		t.Fatal("expected validation error for invalid status")
	} else if appErr, ok := err.(*response.AppError); !ok || appErr.Status != http.StatusBadRequest {
		t.Fatalf("expected 400 AppError, got %v", err)
	}

	if _, _, err := svc.ListBuyerOrders(context.Background(), uuid.New(), " processing ", 0, 200); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotStatus != "processing" || gotPage != 1 || gotPerPage != 20 {
		t.Fatalf("unexpected normalized args: status=%q page=%d perPage=%d", gotStatus, gotPage, gotPerPage)
	}
}

func TestOrderService_CreateReview_Validation(t *testing.T) {
	called := false
	svc := NewOrderService(&mockOrderRepo{
		createReviewFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID, rating int, body string) (*domain.Review, error) {
			called = true
			return &domain.Review{Rating: rating, Body: body}, nil
		},
	})

	uid := uuid.New()
	itemID := uuid.New()

	if _, err := svc.CreateReview(context.Background(), uid, uuid.Nil, 5, "Bagus banget"); err == nil {
		t.Fatal("expected error for nil orderItemID")
	}
	if _, err := svc.CreateReview(context.Background(), uid, itemID, 0, "Bagus banget"); err == nil {
		t.Fatal("expected error for rating 0")
	}
	if _, err := svc.CreateReview(context.Background(), uid, itemID, 6, "Bagus banget"); err == nil {
		t.Fatal("expected error for rating 6")
	}
	if _, err := svc.CreateReview(context.Background(), uid, itemID, 5, "  ab  "); err == nil {
		t.Fatal("expected error for short review body")
	}
	if _, err := svc.CreateReview(context.Background(), uid, itemID, 5, strings.Repeat("a", 2001)); err == nil {
		t.Fatal("expected error for overly long review body")
	}
	if called {
		t.Fatal("repo should not be called on invalid inputs")
	}

	rev, err := svc.CreateReview(context.Background(), uid, itemID, 5, "  Produk halu mantap!  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called || rev.Body != "Produk halu mantap!" {
		t.Fatalf("expected trimmed body passed to repo, got %+v", rev)
	}
}

func TestOrderService_CancelOrder_LengthLimit(t *testing.T) {
	var gotReason string
	svc := NewOrderService(&mockOrderRepo{
		cancelBuyerOrderFn: func(_ context.Context, _, _ uuid.UUID, reason string) (*domain.Order, error) {
			gotReason = reason
			return &domain.Order{Status: "cancelled"}, nil
		},
	})

	if _, err := svc.CancelOrder(context.Background(), uuid.New(), uuid.New(), strings.Repeat("x", 501)); err == nil {
		t.Fatal("expected validation error for reason > 500 chars")
	}

	if _, err := svc.CancelOrder(context.Background(), uuid.New(), uuid.New(), "  Salah pilih varian  "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotReason != "Salah pilih varian" {
		t.Fatalf("expected trimmed reason, got %q", gotReason)
	}
}
