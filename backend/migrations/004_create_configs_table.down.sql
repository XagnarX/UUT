-- Drop configs table
DROP TRIGGER IF EXISTS update_configs_updated_at ON configs;

DROP INDEX IF EXISTS idx_configs_is_editable;
DROP INDEX IF EXISTS idx_configs_key;

DROP TABLE IF EXISTS configs;