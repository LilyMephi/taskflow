package database

import (
	"context"

	"encoding/json"
	"github.com/google/uuid"
	"time"
)

type IdempotencyStatus string

const (
	StatusInProgress IdempotencyStatus = "in_progress"
	StatusCompleted  IdempotencyStatus = "completed"
	StatusFailed     IdempotencyStatus = "failed"
)

type IdempotencyKey struct {
	UserID         uuid.UUID         `db:"user_id"`
	IdempotencyKey string            `db:"idempotency_key"`
	RequestHash    []byte            `db:"request_hash"`
	Status         IdempotencyStatus `db:"status"`
	ResponseCode   *int              `db:"response_code"`
	ResponseBody   json.RawMessage   `db:"response_body"`
	CreatedAt      time.Time         `db:"created_at"`
	ExpiresAt      time.Time         `db:"expires_at"`
}

func (r *Repository) AcquireKey(ctx context.Context, key uuid.UUID, userID uuid.UUID, reqHash string) (*IdempotencyKey, bool, error) {
	query := `
		WITH inserted AS (
			INSERT INTO idempotency_keys (idempotency_key, user_id, request_hash, status)
			VALUES ($1, $2, $3, 'IN_PROGRESS')
			ON CONFLICT (idempotency_key) DO NOTHING
			RETURNING idempotency_key, request_hash, response_code, response_body, status
		)
		SELECT * FROM inserted
		UNION ALL
		SELECT idempotency_key, request_hash, response_code, response_body, status
		FROM idempotency_keys
		WHERE idempotency_key = $1;
	`
	var rec IdempotencyKey
	err := r.pool.QueryRow(ctx, query, key, userID, reqHash).Scan(
		&rec.IdempotencyKey, &rec.RequestHash, &rec.ResponseCode, &rec.ResponseBody, &rec.Status,
	)
	if err != nil {
		return nil, false, err
	}

	// Если статус IN_PROGRESS и запись только что создана — мы захватили ключ
	isNew := rec.Status == "IN_PROGRESS" && *rec.ResponseCode == 0
	return &rec, isNew, nil
}
