-- Drop monitoring_stats table and related objects
DROP VIEW IF EXISTS recent_monitoring_stats;

DROP INDEX IF EXISTS idx_monitoring_stats_name_timestamp;
DROP INDEX IF EXISTS idx_monitoring_stats_timestamp;
DROP INDEX IF EXISTS idx_monitoring_stats_name;

DROP TABLE IF EXISTS monitoring_stats;