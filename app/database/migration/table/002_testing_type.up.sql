CREATE INDEX idx_testings_active_type_id ON testing.testings(testing_type_id,id) WHERE deleted_at IS NULL;
