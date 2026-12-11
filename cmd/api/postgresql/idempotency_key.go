package database

import (
	"uuid"
	"context"
)

type IdempotencyRecord struct {
	Key          uuid.UUID
	RequestHash  string
	ResponseCode int
	ResponseBody []byte
	Status       string
}


func (r *Repository) AcquireKey(ctx context.Context, key uuid.UUID, userID uuid.UUID, reqHash string) (*IdempotencyRecord, bool, error) {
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
	var rec IdempotencyRecord
	err := r.pool.QueryRow(ctx, query, key, userID, reqHash).Scan(
		&rec.Key, &rec.RequestHash, &rec.ResponseCode, &rec.ResponseBody, &rec.Status,
	)
	if err != nil {
		return nil, false, err
	}

	// Если статус IN_PROGRESS и запись только что создана — мы захватили ключ
	isNew := rec.Status == "IN_PROGRESS" && rec.ResponseCode == 0
	return &rec, isNew, nil
}