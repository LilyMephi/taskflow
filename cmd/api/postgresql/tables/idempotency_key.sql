create table idempotency_keys (
    user_id       bigint not null,
    key           text not null,
    request_hash  bytea not null,
    status        text not null check (status in ('in_progress','completed','failed')),
    response_code int,
    response_body jsonb,
    created_at    timestamptz not null default now(),
    expires_at    timestamptz not null default now() + interval '24 hours',
    primary key (user_id, key)
);

CREATE INDEX idx_idempotency_keys_created_at ON idempotency_keys (created_at);
