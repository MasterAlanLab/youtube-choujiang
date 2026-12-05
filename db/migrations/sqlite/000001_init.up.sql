CREATE TABLE users (
  id TEXT PRIMARY KEY NOT NULL,
  email TEXT NOT NULL UNIQUE,
  password TEXT NOT NULL,
  is_admin BOOLEAN NOT NULL DEFAULT FALSE,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  deleted_at BIGINT
);
CREATE TABLE sessions (
  token TEXT PRIMARY KEY NOT NULL,
  user_id TEXT NOT NULL REFERENCES users(id),
  expires_at BIGINT NOT NULL,
  deleted_at BIGINT
);
CREATE TABLE oauth_flows (
  state_hash TEXT PRIMARY KEY NOT NULL,
  verifier TEXT NOT NULL,
  return_path TEXT NOT NULL,
  expires_at BIGINT NOT NULL,
  deleted_at BIGINT
);
CREATE TABLE claim_sessions (
  token TEXT PRIMARY KEY NOT NULL,
  identity TEXT NOT NULL,
  expires_at BIGINT NOT NULL,
  deleted_at BIGINT
);
CREATE TABLE prizes (
  id TEXT PRIMARY KEY NOT NULL,
  name TEXT NOT NULL,
  image TEXT NOT NULL,
  summary TEXT NOT NULL,
  description TEXT NOT NULL,
  value_label TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('code','link','text','manual')),
  instructions TEXT NOT NULL,
  expiry BIGINT NOT NULL,
  secret TEXT NOT NULL,
  enabled BOOLEAN NOT NULL,
  created_at BIGINT NOT NULL,
  updated_at BIGINT NOT NULL,
  deleted_at BIGINT
);
CREATE TABLE giveaways (
  id TEXT PRIMARY KEY NOT NULL,
  slug TEXT NOT NULL UNIQUE,
  title TEXT NOT NULL,
  organizer TEXT NOT NULL,
  cover TEXT NOT NULL,
  summary TEXT NOT NULL,
  description TEXT NOT NULL,
  rules TEXT NOT NULL,
  video_id TEXT NOT NULL,
  timezone TEXT NOT NULL,
  starts_at BIGINT NOT NULL,
  ends_at BIGINT NOT NULL,
  draw_at BIGINT NOT NULL,
  claim_by BIGINT NOT NULL,
  config TEXT NOT NULL,
  stage TEXT NOT NULL CHECK (stage IN ('draft','open','drawn','published','cancelled')),
  visible BOOLEAN NOT NULL,
  video_title TEXT NOT NULL DEFAULT '',
  video_image TEXT NOT NULL DEFAULT '',
  sync_state TEXT NOT NULL DEFAULT '',
  sync_error TEXT NOT NULL DEFAULT '',
  sync_at BIGINT NOT NULL DEFAULT 0,
  sync_count BIGINT NOT NULL DEFAULT 0,
  eligible_count BIGINT NOT NULL DEFAULT 0,
  created_at BIGINT NOT NULL,
  updated_at BIGINT NOT NULL,
  deleted_at BIGINT
);
CREATE TABLE awards (
  id TEXT PRIMARY KEY NOT NULL,
  giveaway_id TEXT NOT NULL REFERENCES giveaways(id),
  prize_id TEXT NOT NULL REFERENCES prizes(id),
  name TEXT NOT NULL,
  quantity BIGINT NOT NULL CHECK (quantity > 0),
  position BIGINT NOT NULL,
  deleted_at BIGINT
);
CREATE INDEX awards_giveaway ON awards(giveaway_id, position);
CREATE TABLE comments (
  giveaway_id TEXT NOT NULL REFERENCES giveaways(id),
  comment_id TEXT NOT NULL,
  author TEXT NOT NULL,
  channel_hash TEXT NOT NULL,
  body TEXT NOT NULL,
  published_at BIGINT NOT NULL,
  updated_at BIGINT NOT NULL,
  recorded_at BIGINT NOT NULL,
  exclusion TEXT NOT NULL,
  deleted_at BIGINT,
  PRIMARY KEY (giveaway_id, comment_id)
);
CREATE INDEX comments_pool ON comments(giveaway_id, exclusion, published_at);
CREATE TABLE draws (
  giveaway_id TEXT PRIMARY KEY NOT NULL REFERENCES giveaways(id),
  actor TEXT NOT NULL REFERENCES users(id),
  created_at BIGINT NOT NULL,
  candidates BIGINT NOT NULL,
  pool_digest TEXT NOT NULL,
  deleted_at BIGINT
);
CREATE TABLE winners (
  id TEXT PRIMARY KEY NOT NULL,
  giveaway_id TEXT NOT NULL REFERENCES giveaways(id),
  award_id TEXT NOT NULL REFERENCES awards(id),
  prize_id TEXT NOT NULL REFERENCES prizes(id),
  award_name TEXT NOT NULL,
  prize_name TEXT NOT NULL,
  prize_image TEXT NOT NULL,
  kind TEXT NOT NULL,
  instructions TEXT NOT NULL,
  prize_expiry BIGINT NOT NULL,
  secret TEXT NOT NULL,
  channel_hash TEXT NOT NULL,
  author TEXT NOT NULL,
  masked_name TEXT NOT NULL,
  comment_id TEXT NOT NULL,
  position BIGINT NOT NULL,
  drawn_at BIGINT NOT NULL,
  claimed_at BIGINT NOT NULL DEFAULT 0,
  fulfilled_at BIGINT NOT NULL DEFAULT 0,
  notified_at BIGINT NOT NULL DEFAULT 0,
  contact TEXT NOT NULL DEFAULT '',
  deleted_at BIGINT,
  UNIQUE (award_id, channel_hash)
);
CREATE INDEX winners_identity ON winners(channel_hash);
CREATE INDEX winners_giveaway ON winners(giveaway_id);
CREATE TABLE inventory (
  id TEXT PRIMARY KEY NOT NULL,
  prize_id TEXT NOT NULL REFERENCES prizes(id),
  fingerprint TEXT NOT NULL,
  secret TEXT NOT NULL,
  expiry BIGINT NOT NULL,
  winner_id TEXT UNIQUE REFERENCES winners(id),
  claimed_at BIGINT NOT NULL DEFAULT 0,
  enabled BOOLEAN NOT NULL DEFAULT TRUE,
  created_at BIGINT NOT NULL,
  deleted_at BIGINT,
  UNIQUE (prize_id, fingerprint)
);
CREATE INDEX inventory_prize ON inventory(prize_id);
CREATE TABLE audit_logs (
  id TEXT PRIMARY KEY NOT NULL,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  subject TEXT NOT NULL,
  created_at BIGINT NOT NULL,
  deleted_at BIGINT
);
