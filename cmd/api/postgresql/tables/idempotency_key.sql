create table idempotency_keys (
user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
idempotency_key TEXT NOT NULL,
request_hash BYTEA NOT NULL,
status TEXT NOT NULL CHECK (status IN ('in_progress','completed','failed')),
response_code INT,
response_body JSONB,
created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + interval '24 hours'),
PRIMARY KEY (user_id, idempotency_key)
);