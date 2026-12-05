CREATE TABLE privacy_blocks (
  channel_hash TEXT PRIMARY KEY NOT NULL,
  created_at BIGINT NOT NULL,
  deleted_at BIGINT
);
