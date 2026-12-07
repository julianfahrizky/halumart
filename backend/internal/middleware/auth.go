package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	jwtpkg "halumart/backend/internal/pkg/jwt"
	"halumart/backend/internal/pkg/response"
)

type ctxKey string

const (
	CtxUserID ctxKey = "user_id"
	CtxRole   ctxKey = "role"
)

func Auth(jwtSecret string, db *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token autentikasi tidak ditemukan.", nil)
				return
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwtpkg.ParseAccessToken(jwtSecret, tokenStr)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Token autentikasi tidak valid atau kedaluwarsa.", nil)
				return
			}

			// Verifikasi status aktif & token_version untuk pembatalan akses instan saat user di-suspend
			var status string
			var tokenVersion int
			err = db.QueryRow(r.Context(), `SELECT status, token_version FROM users WHERE id = $1`, claims.UserID).
				Scan(&status, &tokenVersion)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Pengguna tidak ditemukan.", nil)
				return
			}
			if status != "active" {
				response.Error(w, http.StatusForbidden, "ACCOUNT_SUSPENDED", "Akun Anda sedang ditangguhkan oleh admin.", nil)
				return
			}
			if tokenVersion != claims.TokenVersion {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda telah dicabut. Silakan login kembali.", nil)
				return
			}

			ctx := context.WithValue(r.Context(), CtxUserID, claims.UserID)
			ctx = context.WithValue(ctx, CtxRole, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, _ := r.Context().Value(CtxRole).(string)
			if _, ok := allowed[role]; !ok {
				response.Error(w, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk mengakses fitur ini.", nil)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(CtxUserID).(uuid.UUID)
	return id, ok
}

