CREATE TABLE claim_sessions (
  token TEXT PRIMARY KEY NOT NULL,
  identity TEXT NOT NULL,
  expires_at BIGINT NOT NULL,
  deleted_at BIGINT
);
