-- Restores the prize library structure. Removed codes, private prize content
-- and delivery state cannot be recovered: every award gets its own manual
-- prize named after its prize text, and the code inventory starts empty.
ALTER TABLE winners RENAME TO winners_new;
ALTER TABLE awards RENAME TO awards_new;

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
INSERT INTO prizes (id,name,image,summary,description,value_label,kind,instructions,expiry,secret,enabled,created_at,updated_at)
SELECT a.id,CASE WHEN a.prize='' THEN a.name ELSE a.prize END,'','','','','manual','',0,'',TRUE,g.created_at,g.created_at
FROM awards_new a JOIN giveaways g ON g.id=a.giveaway_id;

CREATE TABLE awards (
  id TEXT PRIMARY KEY NOT NULL,
  giveaway_id TEXT NOT NULL REFERENCES giveaways(id),
  prize_id TEXT NOT NULL REFERENCES prizes(id),
  name TEXT NOT NULL,
  quantity BIGINT NOT NULL CHECK (quantity > 0),
  position BIGINT NOT NULL,
  deleted_at BIGINT
);
INSERT INTO awards (id,giveaway_id,prize_id,name,quantity,position,deleted_at)
SELECT id,giveaway_id,id,name,quantity,position,deleted_at FROM awards_new;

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
  comment_body TEXT NOT NULL DEFAULT '',
  comment_published_at BIGINT NOT NULL DEFAULT 0,
  UNIQUE (award_id, channel_hash)
);
INSERT INTO winners (id,giveaway_id,award_id,prize_id,award_name,prize_name,prize_image,kind,instructions,prize_expiry,
secret,channel_hash,author,masked_name,comment_id,position,drawn_at,deleted_at,comment_body,comment_published_at)
SELECT id,giveaway_id,award_id,award_id,award_name,prize_name,'','manual','',0,
'',channel_hash,author,masked_name,comment_id,position,drawn_at,deleted_at,comment_body,comment_published_at
FROM winners_new;

DROP TABLE winners_new;
DROP TABLE awards_new;
CREATE INDEX awards_giveaway ON awards(giveaway_id, position);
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
