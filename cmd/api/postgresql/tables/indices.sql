CREATE INDEX idx_idempotency_keys_created_at ON idempotency_keys (expires_at);
CREATE INDEX idx_tasks_user_id ON tasks (cuser_id, created_at DESC);
