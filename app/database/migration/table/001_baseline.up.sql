CREATE SCHEMA IF NOT EXISTS auth;
CREATE SCHEMA IF NOT EXISTS reference;
CREATE SCHEMA IF NOT EXISTS testing;
CREATE TABLE IF NOT EXISTS auth.users (
 id bigserial PRIMARY KEY, email text NOT NULL, salt bytea NOT NULL,
 password_hash bytea NOT NULL, role text NOT NULL DEFAULT 'user'
);
ALTER TABLE auth.users ADD COLUMN IF NOT EXISTS role text NOT NULL DEFAULT 'user';
CREATE UNIQUE INDEX IF NOT EXISTS idx_auth_users_email ON auth.users(email);
CREATE TABLE IF NOT EXISTS auth.sessions (
 id text PRIMARY KEY, user_id bigint NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
 expires_at timestamptz NOT NULL, revoked_at timestamptz
);
CREATE INDEX IF NOT EXISTS idx_auth_sessions_user_id ON auth.sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_auth_sessions_expires_at ON auth.sessions(expires_at);
CREATE TABLE IF NOT EXISTS auth.refresh_tokens (
 hash text PRIMARY KEY, session_id text NOT NULL REFERENCES auth.sessions(id) ON DELETE CASCADE, used boolean NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_auth_refresh_tokens_session_id ON auth.refresh_tokens(session_id);
CREATE TABLE IF NOT EXISTS reference.testing_types (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz, name text
);
CREATE TABLE IF NOT EXISTS testing.testings (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 name text, testing_type_id bigint REFERENCES reference.testing_types(id)
);
CREATE INDEX IF NOT EXISTS idx_reference_testing_types_deleted_at ON reference.testing_types(deleted_at);
CREATE INDEX IF NOT EXISTS idx_testing_testings_deleted_at ON testing.testings(deleted_at);
