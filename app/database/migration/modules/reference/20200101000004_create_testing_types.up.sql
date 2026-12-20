CREATE SCHEMA IF NOT EXISTS reference;
CREATE TABLE reference.testing_types (
 id bigserial PRIMARY KEY, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz, name text
);
CREATE INDEX IF NOT EXISTS idx_reference_testing_types_deleted_at ON reference.testing_types(deleted_at);
