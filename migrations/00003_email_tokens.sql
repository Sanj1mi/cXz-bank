-- +goose Up
CREATE TABLE email_tokens(
  token_hash BYTEA PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id)
ON DELETE CASCADE,
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX email_tokens_user_idx
ON email_tokens(user_id);
-- +goose Down
DROP TABLE email_tokens;
