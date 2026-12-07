package handler

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"halumart/backend/internal/pkg/response"
)

type HealthHandler struct {
	db *pgxpool.Pool
}

func NewHealthHandler(db *pgxpool.Pool) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Healthz(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"}, nil)
}

func (h *HealthHandler) Readyz(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(r.Context()); err != nil {
		response.Error(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Basis data belum siap.", nil)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ready"}, nil)
}

