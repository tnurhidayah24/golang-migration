CREATE SCHEMA IF NOT EXISTS testing;
CREATE TABLE testing.testings (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz,
 name text, testing_type_id bigint REFERENCES reference.testing_types(id)
);
CREATE INDEX IF NOT EXISTS idx_testing_testings_deleted_at ON testing.testings(deleted_at);
