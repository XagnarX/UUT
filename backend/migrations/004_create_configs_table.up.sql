-- Create configs table for system configuration management
CREATE TABLE IF NOT EXISTS configs (
    id SERIAL PRIMARY KEY,
    key VARCHAR(100) UNIQUE NOT NULL,
    value TEXT NOT NULL,
    data_type VARCHAR(20) DEFAULT 'string' CHECK (data_type IN ('string', 'integer', 'boolean', 'json', 'duration')),
    description TEXT,
    is_editable BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_configs_key ON configs(key);
CREATE INDEX IF NOT EXISTS idx_configs_is_editable ON configs(is_editable);

-- Create trigger for updated_at
CREATE TRIGGER update_configs_updated_at
    BEFORE UPDATE ON configs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Insert default configuration values
INSERT INTO configs (key, value, data_type, description, is_editable) VALUES
('block_range', '10', 'integer', 'Number of blocks to monitor in each batch', true),
('monitoring_enabled', 'true', 'boolean', 'Enable/disable blockchain monitoring', true),
('analysis_time_window', '1h', 'duration', 'Time window for suspicious activity analysis', true),
('min_consecutive_count', '3', 'integer', 'Minimum consecutive transactions to flag as suspicious', true),
('amount_threshold', '100', 'string', 'Minimum amount threshold for suspicious activity detection', true),
('websocket_retry_interval', '5s', 'duration', 'Interval between WebSocket reconnection attempts', true),
('max_retry_attempts', '3', 'integer', 'Maximum retry attempts for failed operations', true),
('database_cleanup_interval', '24h', 'duration', 'Interval for database cleanup operations', false),
('transaction_batch_size', '100', 'integer', 'Batch size for transaction processing', true),
('log_level', 'info', 'string', 'Application log level', true)
ON CONFLICT (key) DO NOTHING;