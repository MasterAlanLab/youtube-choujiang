ALTER TABLE winners ADD COLUMN comment_body TEXT NOT NULL DEFAULT '';
ALTER TABLE winners ADD COLUMN comment_published_at BIGINT NOT NULL DEFAULT 0;

UPDATE winners SET
  comment_body=COALESCE((SELECT c.body FROM comments c WHERE c.giveaway_id=winners.giveaway_id AND c.comment_id=winners.comment_id AND c.deleted_at IS NULL),''),
  comment_published_at=COALESCE((SELECT c.published_at FROM comments c WHERE c.giveaway_id=winners.giveaway_id AND c.comment_id=winners.comment_id AND c.deleted_at IS NULL),0)
WHERE deleted_at IS NULL AND comment_id<>'';
