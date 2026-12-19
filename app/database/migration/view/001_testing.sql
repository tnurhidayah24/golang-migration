CREATE OR REPLACE VIEW testing.v_testing AS
SELECT t.id, t.name, t.created_at, t.updated_at, t.deleted_at,
       r.id AS testing_type_id, r.name AS testing_type_name
FROM testing.testings t
LEFT JOIN reference.testing_types r ON r.id = t.testing_type_id
WHERE t.deleted_at IS NULL;
