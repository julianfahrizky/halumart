package scheduler

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
)

const (
	lockTrackingSimulator   int64 = 900101
	lockLedgerReconciler    int64 = 900102
	lockIdempotencyCleanup  int64 = 900103
)

type Worker struct {
	db     *pgxpool.Pool
	logger zerolog.Logger
}

func NewWorker(db *pgxpool.Pool, logger zerolog.Logger) *Worker {
	return &Worker{db: db, logger: logger}
}

func (w *Worker) Run(ctx context.Context) {
	w.logger.Info().Msg("HaluMart worker started")

	trackingTicker := time.NewTicker(5 * time.Minute)
	reconcileTicker := time.NewTicker(1 * time.Hour)
	cleanupTicker := time.NewTicker(6 * time.Hour)
	defer trackingTicker.Stop()
	defer reconcileTicker.Stop()
	defer cleanupTicker.Stop()

	// Jalankan satu kali saat startup untuk verifikasi awal
	w.withAdvisoryLock(ctx, lockLedgerReconciler, "ledger_reconciler", w.reconcileLedger)

	for {
		select {
		case <-ctx.Done():
			w.logger.Info().Msg("HaluMart worker shutting down")
			return
		case <-trackingTicker.C:
			w.withAdvisoryLock(ctx, lockTrackingSimulator, "tracking_simulator", w.advanceSimulatedTracking)
		case <-reconcileTicker.C:
			w.withAdvisoryLock(ctx, lockLedgerReconciler, "ledger_reconciler", w.reconcileLedger)
		case <-cleanupTicker.C:
			w.withAdvisoryLock(ctx, lockIdempotencyCleanup, "idempotency_cleanup", w.cleanupExpired)
		}
	}
}

func (w *Worker) withAdvisoryLock(ctx context.Context, lockID int64, jobName string, fn func(context.Context) error) {
	conn, err := w.db.Acquire(ctx)
	if err != nil {
		w.logger.Error().Err(err).Str("job", jobName).Msg("failed to acquire DB connection")
		return
	}
	defer conn.Release()

	var acquired bool
	if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, lockID).Scan(&acquired); err != nil {
		w.logger.Error().Err(err).Str("job", jobName).Msg("advisory lock query error")
		return
	}
	if !acquired {
		w.logger.Debug().Str("job", jobName).Msg("job skipped: advisory lock held by another instance")
		return
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockID)
	}()

	if err := fn(ctx); err != nil {
		w.logger.Error().Err(err).Str("job", jobName).Msg("job execution failed")
	}
}

func (w *Worker) advanceSimulatedTracking(ctx context.Context) error {
	rows, err := w.db.Query(ctx, `
		SELECT o.id, o.order_no, o.user_id, o.status, o.store_id, s.owner_id, o.total
		FROM orders o
		JOIN stores s ON s.id = o.store_id
		WHERE o.status IN ('shipped', 'in_transit')
		  AND o.updated_at < NOW() - INTERVAL '10 minutes'
		LIMIT 50
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type candidate struct {
		id           uuid.UUID
		orderNo      string
		userID       uuid.UUID
		status       string
		storeID      uuid.UUID
		storeOwnerID uuid.UUID
		total        int64
	}
	var list []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.orderNo, &c.userID, &c.status, &c.storeID, &c.storeOwnerID, &c.total); err != nil {
			return err
		}
		list = append(list, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, c := range list {
		tx, err := w.db.Begin(ctx)
		if err != nil {
			continue
		}

		var currentStatus string
		if err := tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1 FOR UPDATE`, c.id).Scan(&currentStatus); err != nil || currentStatus != c.status {
			_ = tx.Rollback(ctx)
			continue
		}

		nextStatus := "in_transit"
		msg := "Paket sedang naik roket kardus melewati gerbang tol imajinasi."
		if c.status == "in_transit" {
			nextStatus = "completed"
			msg = "Paket telah tiba di alam nyata (simulasi selesai). Terima kasih sudah berhalu!"
		}

		if _, err := tx.Exec(ctx, `
			UPDATE orders
			SET status = $1,
			    completed_at = CASE WHEN $1 = 'completed' THEN NOW() ELSE completed_at END,
			    updated_at = NOW()
			WHERE id = $2
		`, nextStatus, c.id); err != nil {
			_ = tx.Rollback(ctx)
			continue
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO order_tracking (order_id, status, message) VALUES ($1, $2, $3)
		`, c.id, nextStatus, msg); err != nil {
			_ = tx.Rollback(ctx)
			continue
		}

		if nextStatus == "completed" {
			if _, err := tx.Exec(ctx, `UPDATE stores SET virtual_revenue = virtual_revenue + $1, updated_at = NOW() WHERE id = $2`, c.total, c.storeID); err != nil {
				_ = tx.Rollback(ctx)
				continue
			}
			if _, err := tx.Exec(ctx, `
				UPDATE products p
				SET sold_count = p.sold_count + sub.total_qty, updated_at = NOW()
				FROM (SELECT product_id, SUM(qty) AS total_qty FROM order_items WHERE order_id = $1 GROUP BY product_id) sub
				WHERE p.id = sub.product_id
			`, c.id); err != nil {
				_ = tx.Rollback(ctx)
				continue
			}
			_, _ = tx.Exec(ctx, `
				INSERT INTO notifications (user_id, title, body, ref_type, ref_id)
				VALUES ($1, $2, $3, 'order', $4)
			`, c.userID, "Pesanan Selesai Otomatis ("+c.orderNo+")", msg, c.id)
			_, _ = tx.Exec(ctx, `
				INSERT INTO notifications (user_id, title, body, ref_type, ref_id)
				VALUES ($1, $2, $3, 'seller_order', $4)
			`, c.storeOwnerID, "Pesanan Selesai ("+c.orderNo+")", "Pesanan simulasi telah selesai dan omzet Halu toko bertambah.", c.id)
		} else {
			_, _ = tx.Exec(ctx, `
				INSERT INTO notifications (user_id, title, body, ref_type, ref_id)
				VALUES ($1, $2, $3, 'order', $4)
			`, c.userID, "Update Pengiriman ("+c.orderNo+")", msg, c.id)
		}

		_ = tx.Commit(ctx)
	}
	return nil
}

func (w *Worker) reconcileLedger(ctx context.Context) error {
	rows, err := w.db.Query(ctx, `
		SELECT w.id, w.balance,
		       COALESCE(SUM(CASE WHEN wt.direction = 'credit' THEN wt.amount ELSE -wt.amount END), 0) AS ledger_balance
		FROM wallets w
		LEFT JOIN wallet_transactions wt ON wt.wallet_id = w.id
		GROUP BY w.id, w.balance
		HAVING w.balance <> COALESCE(SUM(CASE WHEN wt.direction = 'credit' THEN wt.amount ELSE -wt.amount END), 0)
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	mismatches := 0
	for rows.Next() {
		var walletID uuid.UUID
		var recorded, ledger int64
		if err := rows.Scan(&walletID, &recorded, &ledger); err != nil {
			return err
		}
		mismatches++
		w.logger.Error().
			Str("wallet_id", walletID.String()).
			Int64("recorded_balance", recorded).
			Int64("ledger_balance", ledger).
			Msg("LEDGER RECONCILIATION MISMATCH DETECTED")
	}
	if mismatches == 0 {
		w.logger.Info().Msg("Ledger reconciliation passed: 0 mismatches")
	}
	return rows.Err()
}

func (w *Worker) cleanupExpired(ctx context.Context) error {
	_, err := w.db.Exec(ctx, `DELETE FROM idempotency_keys WHERE expires_at < NOW()`)
	if err != nil {
		return err
	}
	_, err = w.db.Exec(ctx, `DELETE FROM refresh_tokens WHERE expires_at < NOW() - INTERVAL '7 days'`)
	return err
}

