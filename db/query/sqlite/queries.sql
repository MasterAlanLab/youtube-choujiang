-- name: UpsertGoogleUser :execrows
INSERT INTO users (id,email,google_subject,display_name,avatar_url,is_admin)
VALUES (sqlc.arg(id),sqlc.arg(email),sqlc.arg(google_subject),sqlc.arg(display_name),sqlc.arg(avatar_url),sqlc.arg(is_admin))
ON CONFLICT (google_subject) DO UPDATE SET email=excluded.email,display_name=excluded.display_name,avatar_url=excluded.avatar_url,is_admin=excluded.is_admin
WHERE users.active=TRUE AND users.deleted_at IS NULL;

-- name: UserByEmail :one
SELECT * FROM users WHERE email = sqlc.arg(email) AND deleted_at IS NULL;

-- name: UserByGoogleSubject :one
SELECT * FROM users WHERE google_subject=sqlc.arg(google_subject) AND deleted_at IS NULL;

-- name: LinkGoogleSubject :execrows
UPDATE users SET google_subject=sqlc.arg(google_subject)
WHERE id=sqlc.arg(id) AND google_subject IS NULL AND active=TRUE AND deleted_at IS NULL;

-- name: CreateSession :exec
INSERT INTO sessions (token,user_id,expires_at) VALUES (sqlc.arg(token),sqlc.arg(user_id),sqlc.arg(expires_at));

-- name: SessionUser :one
SELECT u.* FROM users u JOIN sessions s ON s.user_id = u.id AND s.deleted_at IS NULL
WHERE s.token = sqlc.arg(token) AND s.expires_at > sqlc.arg(now_at) AND u.active = TRUE AND u.deleted_at IS NULL;

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token = sqlc.arg(token) AND deleted_at IS NULL;

-- name: CreateFlow :exec
INSERT INTO oauth_flows (state_hash,verifier,return_path,expires_at,purpose,nonce)
VALUES (sqlc.arg(state_hash),sqlc.arg(verifier),sqlc.arg(return_path),sqlc.arg(expires_at),sqlc.arg(purpose),sqlc.arg(nonce));

-- name: ConsumeFlow :one
DELETE FROM oauth_flows WHERE state_hash = sqlc.arg(state_hash) AND expires_at > sqlc.arg(now_at) AND deleted_at IS NULL
RETURNING verifier,return_path,purpose,nonce;

-- name: PurgeSessions :exec
DELETE FROM sessions WHERE expires_at <= sqlc.arg(now_at) AND deleted_at IS NULL;

-- name: PurgeFlows :exec
DELETE FROM oauth_flows WHERE expires_at <= sqlc.arg(now_at) AND deleted_at IS NULL;

-- name: CreateGiveaway :exec
INSERT INTO giveaways (id,slug,title,organizer,cover,summary,description,rules,video_id,timezone,starts_at,ends_at,draw_at,
claim_by,config,visible,stage,created_at,updated_at)
VALUES (sqlc.arg(id),sqlc.arg(slug),sqlc.arg(title),sqlc.arg(organizer),sqlc.arg(cover),sqlc.arg(summary),sqlc.arg(description),
sqlc.arg(rules),sqlc.arg(video_id),sqlc.arg(timezone),sqlc.arg(starts_at),sqlc.arg(ends_at),sqlc.arg(draw_at),sqlc.arg(claim_by),
sqlc.arg(config),sqlc.arg(visible),'draft',sqlc.arg(created_at),sqlc.arg(updated_at));

-- name: UpdateGiveaway :execrows
UPDATE giveaways SET slug=sqlc.arg(slug),title=sqlc.arg(title),organizer=sqlc.arg(organizer),cover=sqlc.arg(cover),
summary=sqlc.arg(summary),description=sqlc.arg(description),rules=sqlc.arg(rules),video_id=sqlc.arg(video_id),
timezone=sqlc.arg(timezone),starts_at=sqlc.arg(starts_at),ends_at=sqlc.arg(ends_at),draw_at=sqlc.arg(draw_at),
claim_by=sqlc.arg(claim_by),config=sqlc.arg(config),visible=sqlc.arg(visible),updated_at=sqlc.arg(updated_at)
WHERE id=sqlc.arg(id) AND stage='draft' AND deleted_at IS NULL;

-- name: Giveaway :one
SELECT * FROM giveaways WHERE id=sqlc.arg(id) AND deleted_at IS NULL;

-- name: PublicGiveaway :one
SELECT * FROM giveaways WHERE slug=sqlc.arg(slug) AND visible=TRUE AND stage<>'draft' AND deleted_at IS NULL;

-- name: Giveaways :many
SELECT * FROM giveaways WHERE deleted_at IS NULL ORDER BY starts_at DESC,id;

-- name: PublicGiveaways :many
SELECT * FROM giveaways WHERE visible=TRUE AND stage<>'draft' AND deleted_at IS NULL ORDER BY starts_at DESC,id;

-- name: SetStage :execrows
UPDATE giveaways SET stage=sqlc.arg(stage),updated_at=sqlc.arg(updated_at)
WHERE id=sqlc.arg(id) AND stage=sqlc.arg(previous) AND deleted_at IS NULL;

-- name: AddAward :exec
INSERT INTO awards (id,giveaway_id,name,prize,quantity,position)
VALUES (sqlc.arg(id),sqlc.arg(giveaway_id),sqlc.arg(name),sqlc.arg(prize),sqlc.arg(quantity),sqlc.arg(position));

-- name: RemoveAwards :exec
DELETE FROM awards WHERE giveaway_id=sqlc.arg(giveaway_id) AND deleted_at IS NULL;

-- name: Awards :many
SELECT id,giveaway_id,name,prize,quantity,position FROM awards
WHERE deleted_at IS NULL ORDER BY giveaway_id,position;

-- name: SetSync :execrows
UPDATE giveaways SET sync_state=sqlc.arg(sync_state),sync_error=sqlc.arg(sync_error),sync_at=sqlc.arg(sync_at),
sync_count=sqlc.arg(sync_count),eligible_count=sqlc.arg(eligible_count),video_title=sqlc.arg(video_title),video_image=sqlc.arg(video_image)
WHERE id=sqlc.arg(id) AND stage='open' AND deleted_at IS NULL;

-- name: UpdateSyncCount :exec
UPDATE giveaways SET sync_count=sqlc.arg(sync_count) WHERE id=sqlc.arg(id) AND stage='open' AND sync_state='running' AND deleted_at IS NULL;

-- name: RecoverSync :exec
UPDATE giveaways SET sync_state='failed',sync_error='syncInterrupted' WHERE sync_state='running' AND sync_at<sqlc.arg(cutoff) AND deleted_at IS NULL;

-- name: DeleteComments :exec
DELETE FROM comments WHERE giveaway_id=sqlc.arg(giveaway_id) AND deleted_at IS NULL;

-- name: AddComment :exec
INSERT INTO comments (giveaway_id,comment_id,author,channel_hash,body,published_at,updated_at,recorded_at,exclusion)
VALUES (sqlc.arg(giveaway_id),sqlc.arg(comment_id),sqlc.arg(author),sqlc.arg(channel_hash),sqlc.arg(body),
sqlc.arg(published_at),sqlc.arg(updated_at),sqlc.arg(recorded_at),sqlc.arg(exclusion));

-- name: Candidates :many
SELECT * FROM comments WHERE giveaway_id=sqlc.arg(giveaway_id) AND exclusion='' AND deleted_at IS NULL ORDER BY comment_id;

-- name: PreviewComments :many
SELECT * FROM comments WHERE giveaway_id=sqlc.arg(giveaway_id) AND deleted_at IS NULL
AND (lower(author) LIKE sqlc.arg(pattern) OR lower(body) LIKE sqlc.arg(pattern))
ORDER BY published_at DESC,comment_id LIMIT sqlc.arg(max_items) OFFSET sqlc.arg(skip_items);

-- name: AddDraw :exec
INSERT INTO draws (giveaway_id,actor,created_at,candidates,pool_digest)
VALUES (sqlc.arg(giveaway_id),sqlc.arg(actor),sqlc.arg(created_at),sqlc.arg(candidates),sqlc.arg(pool_digest));

-- name: Draw :one
SELECT * FROM draws WHERE giveaway_id=sqlc.arg(giveaway_id) AND deleted_at IS NULL;

-- name: AddWinner :exec
INSERT INTO winners (id,giveaway_id,award_id,award_name,prize_name,channel_hash,author,masked_name,comment_id,
comment_body,comment_published_at,position,drawn_at)
VALUES (sqlc.arg(id),sqlc.arg(giveaway_id),sqlc.arg(award_id),sqlc.arg(award_name),sqlc.arg(prize_name),sqlc.arg(channel_hash),
sqlc.arg(author),sqlc.arg(masked_name),sqlc.arg(comment_id),sqlc.arg(comment_body),sqlc.arg(comment_published_at),sqlc.arg(position),sqlc.arg(drawn_at));

-- name: GiveawayWinners :many
SELECT * FROM winners WHERE giveaway_id=sqlc.arg(giveaway_id) AND deleted_at IS NULL ORDER BY position;

-- name: AllWinners :many
SELECT * FROM winners WHERE deleted_at IS NULL ORDER BY drawn_at DESC,position;

-- name: AddAudit :exec
INSERT INTO audit_logs (id,actor,action,subject,created_at)
VALUES (sqlc.arg(id),sqlc.arg(actor),sqlc.arg(action),sqlc.arg(subject),sqlc.arg(created_at));

-- name: Audit :many
SELECT * FROM audit_logs WHERE deleted_at IS NULL ORDER BY created_at DESC,id LIMIT 200;
