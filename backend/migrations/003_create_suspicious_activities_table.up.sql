-- Create suspicious_activities table for tracking anomalous behavior
CREATE TABLE IF NOT EXISTS suspicious_activities (
    id BIGSERIAL PRIMARY KEY,
    address VARCHAR(42) NOT NULL,
    token_address VARCHAR(42) NOT NULL,
    amount DECIMAL(36,18) NOT NULL,
    transaction_count INTEGER NOT NULL,
    time_window_start TIMESTAMP WITH TIME ZONE NOT NULL,
    time_window_end TIMESTAMP WITH TIME ZONE NOT NULL,
    time_window_duration INTERVAL NOT NULL,
    severity INTEGER DEFAULT 1 CHECK (severity >= 1 AND severity <= 5),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'investigating', 'confirmed', 'dismissed')),
    description TEXT,
    related_tx_hashes TEXT[], -- Array of related transaction hashes
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_suspicious_address ON suspicious_activities(address);
CREATE INDEX IF NOT EXISTS idx_suspicious_token_address ON suspicious_activities(token_address);
CREATE INDEX IF NOT EXISTS idx_suspicious_status ON suspicious_activities(status);
CREATE INDEX IF NOT EXISTS idx_suspicious_severity ON suspicious_activities(severity);
CREATE INDEX IF NOT EXISTS idx_suspicious_created_at ON suspicious_activities(created_at);
CREATE INDEX IF NOT EXISTS idx_suspicious_time_window ON suspicious_activities(time_window_start, time_window_end);

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_suspicious_address_token ON suspicious_activities(address, token_address);
CREATE INDEX IF NOT EXISTS idx_suspicious_status_severity ON suspicious_activities(status, severity);

-- Add foreign key constraint to tokens table
ALTER TABLE suspicious_activities
ADD CONSTRAINT fk_suspicious_token
FOREIGN KEY (token_address) REFERENCES tokens(contract_address);

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create trigger to automatically update updated_at
CREATE TRIGGER update_suspicious_activities_updated_at
    BEFORE UPDATE ON suspicious_activities
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();