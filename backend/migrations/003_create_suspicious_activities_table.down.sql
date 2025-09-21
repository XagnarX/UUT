-- Drop suspicious_activities table
DROP TRIGGER IF EXISTS update_suspicious_activities_updated_at ON suspicious_activities;
DROP FUNCTION IF EXISTS update_updated_at_column();

ALTER TABLE suspicious_activities DROP CONSTRAINT IF EXISTS fk_suspicious_token;

DROP INDEX IF EXISTS idx_suspicious_status_severity;
DROP INDEX IF EXISTS idx_suspicious_address_token;
DROP INDEX IF EXISTS idx_suspicious_time_window;
DROP INDEX IF EXISTS idx_suspicious_created_at;
DROP INDEX IF EXISTS idx_suspicious_severity;
DROP INDEX IF EXISTS idx_suspicious_status;
DROP INDEX IF EXISTS idx_suspicious_token_address;
DROP INDEX IF EXISTS idx_suspicious_address;

DROP TABLE IF EXISTS suspicious_activities;