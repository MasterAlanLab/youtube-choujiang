DELETE FROM sessions;
ALTER TABLE oauth_flows DROP COLUMN nonce;
ALTER TABLE oauth_flows DROP COLUMN purpose;
ALTER TABLE users ADD COLUMN password TEXT NOT NULL DEFAULT '';
DROP INDEX users_google_subject;
ALTER TABLE users DROP COLUMN avatar_url;
ALTER TABLE users DROP COLUMN display_name;
ALTER TABLE users DROP COLUMN google_subject;
