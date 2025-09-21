-- Create monitoring_stats table for tracking system performance metrics
CREATE TABLE IF NOT EXISTS monitoring_stats (
    id BIGSERIAL PRIMARY KEY,
    metric_name VARCHAR(100) NOT NULL,
    metric_value DECIMAL(20,6) NOT NULL,
    metric_unit VARCHAR(20),
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    metadata JSONB
);

-- Create indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_monitoring_stats_name ON monitoring_stats(metric_name);
CREATE INDEX IF NOT EXISTS idx_monitoring_stats_timestamp ON monitoring_stats(timestamp);
CREATE INDEX IF NOT EXISTS idx_monitoring_stats_name_timestamp ON monitoring_stats(metric_name, timestamp);

-- Create a view for recent performance metrics
CREATE VIEW recent_monitoring_stats AS
SELECT
    metric_name,
    metric_value,
    metric_unit,
    timestamp,
    metadata
FROM monitoring_stats
WHERE timestamp >= NOW() - INTERVAL '24 hours'
ORDER BY timestamp DESC;