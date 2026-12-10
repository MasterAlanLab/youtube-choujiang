-- The site only draws and publishes winners; the organizer sends prizes
-- personally. Each award now describes its prize in text, and the prize
-- library, code inventory and delivery tracking are removed.
DROP TABLE inventory;

ALTER TABLE awards ADD COLUMN prize TEXT NOT NULL DEFAULT '';
UPDATE awards SET prize=p.name FROM prizes p WHERE p.id=awards.prize_id;
ALTER TABLE awards DROP COLUMN prize_id;

ALTER TABLE winners DROP COLUMN prize_id;
ALTER TABLE winners DROP COLUMN prize_image;
ALTER TABLE winners DROP COLUMN kind;
ALTER TABLE winners DROP COLUMN instructions;
ALTER TABLE winners DROP COLUMN prize_expiry;
ALTER TABLE winners DROP COLUMN secret;
ALTER TABLE winners DROP COLUMN claimed_at;
ALTER TABLE winners DROP COLUMN fulfilled_at;
ALTER TABLE winners DROP COLUMN notified_at;
ALTER TABLE winners DROP COLUMN contact;

DROP TABLE prizes;
