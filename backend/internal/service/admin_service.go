package service

import (
	"context"
	"net/http"
	"strings"
	"time"

	"halumart/backend/internal/domain"
	"halumart/backend/internal/pkg/hash"
	"halumart/backend/internal/pkg/response"
	"halumart/backend/internal/repository"

	"github.com/google/uuid"
)

type AdminService struct {
	repo *repository.AdminRepository
}

func NewAdminService(repo *repository.AdminRepository) *AdminService {
	return &AdminService{repo: repo}
}

func (s *AdminService) GetDashboardStats(ctx context.Context) (*domain.AdminDashboardStats, error) {
	return s.repo.GetDashboardStats(ctx)
}

func (s *AdminService) ListUsers(ctx context.Context, q string, page, perPage int) ([]repository.AdminUserRow, int64, error) {
	return s.repo.ListUsers(ctx, q, page, perPage)
}

func (s *AdminService) SetUserStatus(ctx context.Context, adminID, targetID uuid.UUID, status, reason, ip string) error {
	return s.repo.SetUserStatus(ctx, adminID, targetID, status, strings.TrimSpace(reason), ip)
}

func (s *AdminService) ResetUserPassword(ctx context.Context, adminID, targetID uuid.UUID, newPassword, ip string) error {
	if len(newPassword) < 8 {
		return response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Kata sandi baru minimal 8 karakter.", nil)
	}
	pwHash, err := hash.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.repo.ResetUserPassword(ctx, adminID, targetID, pwHash, ip)
}

func (s *AdminService) DeleteUser(ctx context.Context, adminID, targetID uuid.UUID, reason, ip string) (*repository.DeleteUserResult, error) {
	if adminID == targetID {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Tidak dapat menghapus akun admin yang sedang digunakan.", nil)
	}
	return s.repo.DeleteUser(ctx, adminID, targetID, strings.TrimSpace(reason), ip)
}

func (s *AdminService) ListStores(ctx context.Context, page, perPage int) ([]domain.Store, int64, error) {
	return s.repo.ListStores(ctx, page, perPage)
}

func (s *AdminService) SetStoreStatus(ctx context.Context, adminID, storeID uuid.UUID, status, reason, ip string) error {
	return s.repo.SetStoreStatus(ctx, adminID, storeID, status, strings.TrimSpace(reason), ip)
}

func (s *AdminService) ListProducts(ctx context.Context, page, perPage int) ([]repository.AdminProductRow, int64, error) {
	return s.repo.ListProducts(ctx, page, perPage)
}

func (s *AdminService) ModerateProduct(ctx context.Context, adminID, productID uuid.UUID, status string, isFeatured *bool, reason, ip string) error {
	if status != "" && status != "active" && status != "suspended" && status != "archived" && status != "draft" {
		return response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Status produk tidak valid.", nil)
	}
	return s.repo.ModerateProduct(ctx, adminID, productID, status, isFeatured, strings.TrimSpace(reason), ip)
}

func (s *AdminService) CreateCategory(ctx context.Context, adminID uuid.UUID, parentID *uuid.UUID, name string, sortOrder int, ip string) (*domain.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Nama kategori wajib diisi.", nil)
	}
	return s.repo.CreateCategory(ctx, adminID, parentID, name, sortOrder, ip)
}

func (s *AdminService) UpdateCategory(ctx context.Context, adminID, catID uuid.UUID, name string, sortOrder int, isActive bool, ip string) (*domain.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Nama kategori wajib diisi.", nil)
	}
	return s.repo.UpdateCategory(ctx, adminID, catID, name, sortOrder, isActive, ip)
}

func (s *AdminService) DeleteCategory(ctx context.Context, catID uuid.UUID) error {
	return s.repo.DeleteCategory(ctx, catID)
}

func (s *AdminService) ListOrders(ctx context.Context, status string, page, perPage int) ([]domain.Order, int64, error) {
	return s.repo.ListOrders(ctx, strings.TrimSpace(status), page, perPage)
}

func (s *AdminService) UpdateOrderStatus(ctx context.Context, adminID, orderID uuid.UUID, status, note, ip string) (*domain.Order, error) {
	status = strings.TrimSpace(status)
	if !IsValidOrderStatus(status) {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Status pesanan tidak valid.", nil)
	}
	if status == "cancelled" || status == "refunded" {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Gunakan aksi refund untuk membatalkan atau merefund pesanan agar saldo dan stok dikembalikan.", nil)
	}
	return s.repo.UpdateOrderStatus(ctx, adminID, orderID, status, strings.TrimSpace(note), ip)
}

func (s *AdminService) RefundOrder(ctx context.Context, adminID, orderID uuid.UUID, reason, ip string) (*domain.Order, error) {
	return s.repo.RefundOrder(ctx, adminID, orderID, strings.TrimSpace(reason), ip)
}

func (s *AdminService) ListTopups(ctx context.Context, status string, page, perPage int) ([]repository.AdminTopupRow, int64, error) {
	return s.repo.ListTopups(ctx, strings.TrimSpace(status), page, perPage)
}

func (s *AdminService) ReviewTopup(ctx context.Context, adminID, topupID uuid.UUID, approve bool, note, ip string) (*domain.TopupRequest, error) {
	return s.repo.ReviewTopup(ctx, adminID, topupID, approve, strings.TrimSpace(note), ip)
}

func (s *AdminService) AdjustWallet(ctx context.Context, adminID, targetUserID uuid.UUID, direction string, amount int64, reason, ip string) (*domain.WalletTransaction, int64, error) {
	if direction != "credit" && direction != "debit" {
		return nil, 0, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Direction harus 'credit' atau 'debit'.", nil)
	}
	if amount <= 0 {
		return nil, 0, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Nominal penyesuaian harus > 0.", nil)
	}
	reason = strings.TrimSpace(reason)
	if len(reason) < 3 {
		return nil, 0, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Alasan penyesuaian saldo wajib diisi (min 3 karakter).", nil)
	}
	return s.repo.AdjustWallet(ctx, adminID, targetUserID, direction, amount, reason, ip)
}

func (s *AdminService) ListLedger(ctx context.Context, page, perPage int) ([]repository.AdminLedgerRow, int64, error) {
	return s.repo.ListLedger(ctx, page, perPage)
}

func (s *AdminService) ReconcileLedger(ctx context.Context) (map[string]any, error) {
	return s.repo.ReconcileLedger(ctx)
}

func (s *AdminService) ListVouchers(ctx context.Context) ([]domain.Voucher, error) {
	return s.repo.ListVouchers(ctx)
}

func (s *AdminService) CreateVoucher(ctx context.Context, adminID uuid.UUID, v domain.Voucher, ip string) (*domain.Voucher, error) {
	v.Code = strings.TrimSpace(strings.ToUpper(v.Code))
	if v.Code == "" || v.Value <= 0 || v.Quota < 1 {
		return nil, response.NewAppError(http.StatusBadRequest, "VALIDATION_ERROR", "Kode, nilai, dan kuota voucher wajib valid.", nil)
	}
	if v.PerUserLimit < 1 {
		v.PerUserLimit = 1
	}
	if v.StartsAt.IsZero() {
		v.StartsAt = time.Now().Add(-1 * time.Hour)
	}
	if v.EndsAt.IsZero() || !v.EndsAt.After(v.StartsAt) {
		v.EndsAt = v.StartsAt.Add(30 * 24 * time.Hour)
	}
	return s.repo.CreateVoucher(ctx, adminID, v, ip)
}

func (s *AdminService) UpdateVoucher(ctx context.Context, id uuid.UUID, quota, perUserLimit int, isActive bool) (*domain.Voucher, error) {
	return s.repo.UpdateVoucher(ctx, id, quota, perUserLimit, isActive)
}

func (s *AdminService) DeleteVoucher(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteVoucher(ctx, id)
}

func (s *AdminService) ListBanners(ctx context.Context) ([]domain.Banner, error) {
	return s.repo.ListBanners(ctx)
}

func (s *AdminService) CreateBanner(ctx context.Context, b domain.Banner, active bool) (*domain.Banner, error) {
	return s.repo.CreateBanner(ctx, b, active)
}

func (s *AdminService) UpdateBanner(ctx context.Context, id uuid.UUID, b domain.Banner, active bool) (*domain.Banner, error) {
	return s.repo.UpdateBanner(ctx, id, b, active)
}

func (s *AdminService) DeleteBanner(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteBanner(ctx, id)
}

func (s *AdminService) ListAuditLogs(ctx context.Context, page, perPage int) ([]domain.AuditLog, int64, error) {
	return s.repo.ListAuditLogs(ctx, page, perPage)
}

func (s *AdminService) GetSettings(ctx context.Context) (map[string]any, error) {
	return s.repo.GetSettings(ctx)
}

func (s *AdminService) UpdateSettings(ctx context.Context, adminID uuid.UUID, updates map[string]any, ip string) (map[string]any, error) {
	return s.repo.UpdateSettings(ctx, adminID, updates, ip)
}
