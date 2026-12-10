-- Restores the prize library structure. Removed codes, private prize content
-- and delivery state cannot be recovered: every award gets its own manual
-- prize named after its prize text, and the code inventory starts empty.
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
FROM awards a JOIN giveaways g ON g.id=a.giveaway_id;

ALTER TABLE awards ADD COLUMN prize_id TEXT REFERENCES prizes(id);
UPDATE awards SET prize_id=id;
ALTER TABLE awards ALTER COLUMN prize_id SET NOT NULL;
ALTER TABLE awards DROP COLUMN prize;

ALTER TABLE winners ADD COLUMN prize_id TEXT REFERENCES prizes(id);
UPDATE winners SET prize_id=award_id;
ALTER TABLE winners ALTER COLUMN prize_id SET NOT NULL;
ALTER TABLE winners ADD COLUMN prize_image TEXT NOT NULL DEFAULT '';
ALTER TABLE winners ADD COLUMN kind TEXT NOT NULL DEFAULT 'manual';
ALTER TABLE winners ADD COLUMN instructions TEXT NOT NULL DEFAULT '';
ALTER TABLE winners ADD COLUMN prize_expiry BIGINT NOT NULL DEFAULT 0;
ALTER TABLE winners ADD COLUMN secret TEXT NOT NULL DEFAULT '';
ALTER TABLE winners ADD COLUMN claimed_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE winners ADD COLUMN fulfilled_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE winners ADD COLUMN notified_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE winners ADD COLUMN contact TEXT NOT NULL DEFAULT '';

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
