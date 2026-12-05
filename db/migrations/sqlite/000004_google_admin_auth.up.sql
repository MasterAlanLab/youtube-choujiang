ALTER TABLE users ADD COLUMN google_subject TEXT;
ALTER TABLE users ADD COLUMN display_name TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN avatar_url TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX users_google_subject ON users(google_subject);
ALTER TABLE users DROP COLUMN password;
UPDATE users SET is_admin=FALSE WHERE deleted_at IS NULL;
DELETE FROM sessions;

ALTER TABLE oauth_flows ADD COLUMN purpose TEXT NOT NULL DEFAULT 'claim' CHECK (purpose IN ('claim','admin'));
ALTER TABLE oauth_flows ADD COLUMN nonce TEXT NOT NULL DEFAULT '';
