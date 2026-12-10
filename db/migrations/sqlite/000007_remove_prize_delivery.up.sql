-- The site only draws and publishes winners; the organizer sends prizes
-- personally. Each award now describes its prize in text, and the prize
-- library, code inventory and delivery tracking are removed.
-- SQLite cannot drop columns that carry foreign keys, so awards and winners
-- are rebuilt. Migrations run in one transaction with foreign keys enforced:
-- the old tables are renamed, copied, and dropped child-first.
DROP TABLE inventory;
ALTER TABLE winners RENAME TO winners_old;
ALTER TABLE awards RENAME TO awards_old;

CREATE TABLE awards (
  id TEXT PRIMARY KEY NOT NULL,
  giveaway_id TEXT NOT NULL REFERENCES giveaways(id),
  name TEXT NOT NULL,
  quantity BIGINT NOT NULL CHECK (quantity > 0),
  position BIGINT NOT NULL,
  deleted_at BIGINT,
  prize TEXT NOT NULL DEFAULT ''
);
INSERT INTO awards (id,giveaway_id,name,quantity,position,deleted_at,prize)
SELECT a.id,a.giveaway_id,a.name,a.quantity,a.position,a.deleted_at,COALESCE(p.name,'')
FROM awards_old a LEFT JOIN prizes p ON p.id=a.prize_id;

CREATE TABLE winners (
  id TEXT PRIMARY KEY NOT NULL,
  giveaway_id TEXT NOT NULL REFERENCES giveaways(id),
  award_id TEXT NOT NULL REFERENCES awards(id),
  award_name TEXT NOT NULL,
  prize_name TEXT NOT NULL,
  channel_hash TEXT NOT NULL,
  author TEXT NOT NULL,
  masked_name TEXT NOT NULL,
  comment_id TEXT NOT NULL,
  position BIGINT NOT NULL,
  drawn_at BIGINT NOT NULL,
  deleted_at BIGINT,
  comment_body TEXT NOT NULL DEFAULT '',
  comment_published_at BIGINT NOT NULL DEFAULT 0,
  UNIQUE (award_id, channel_hash)
);
INSERT INTO winners (id,giveaway_id,award_id,award_name,prize_name,channel_hash,author,masked_name,comment_id,
position,drawn_at,deleted_at,comment_body,comment_published_at)
SELECT id,giveaway_id,award_id,award_name,prize_name,channel_hash,author,masked_name,comment_id,
position,drawn_at,deleted_at,comment_body,comment_published_at
FROM winners_old;

DROP TABLE winners_old;
DROP TABLE awards_old;
DROP TABLE prizes;
CREATE INDEX awards_giveaway ON awards(giveaway_id, position);
CREATE INDEX winners_identity ON winners(channel_hash);
CREATE INDEX winners_giveaway ON winners(giveaway_id);
