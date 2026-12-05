ALTER TABLE winners ADD COLUMN comment_body TEXT NOT NULL DEFAULT '';
ALTER TABLE winners ADD COLUMN comment_published_at BIGINT NOT NULL DEFAULT 0;

UPDATE winners w SET comment_body=c.body,comment_published_at=c.published_at
FROM comments c
WHERE c.giveaway_id=w.giveaway_id AND c.comment_id=w.comment_id
AND c.deleted_at IS NULL AND w.deleted_at IS NULL;
