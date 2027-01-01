-- +goose Up
CREATE EXTENSION IF NOT EXISTS citext;
CREATE TABLE users(
  id UUID PRIMARY KEY DEFAULT uuidv7(),
  email citext NOT NULL UNIQUE CHECK(length(email) <= 254),
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'user'CHECK(role IN(
    'user',
    'admin'
  )),
  status TEXT NOT NULL DEFAULT 'pending_email'CHECK(status IN(
    'pending_email',
    'active',
    'blocked'
  )),
  kyc_status TEXT NOT NULL DEFAULT 'not_started'CHECK(kyc_status IN(
    'not_started',
    'pending',
    'approved',
    'rejected'
  )),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
-- +goose Down
DROP TABLE users;
