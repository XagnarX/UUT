-- Create transactions table for storing ERC20 transfer events
CREATE TABLE IF NOT EXISTS transactions (
    id BIGSERIAL PRIMARY KEY,
    tx_hash VARCHAR(66) UNIQUE NOT NULL,
    block_number BIGINT NOT NULL,
    block_hash VARCHAR(66) NOT NULL,
    log_index INTEGER NOT NULL,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    from_address VARCHAR(42) NOT NULL,
    to_address VARCHAR(42) NOT NULL,
    token_address VARCHAR(42) NOT NULL,
    amount DECIMAL(36,18) NOT NULL,
    gas_used BIGINT,
    gas_price BIGINT,
    transaction_fee DECIMAL(36,18),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for efficient queries
CREATE INDEX IF NOT EXISTS idx_transactions_tx_hash ON transactions(tx_hash);
CREATE INDEX IF NOT EXISTS idx_transactions_block_number ON transactions(block_number);
CREATE INDEX IF NOT EXISTS idx_transactions_from_address ON transactions(from_address);
CREATE INDEX IF NOT EXISTS idx_transactions_to_address ON transactions(to_address);
CREATE INDEX IF NOT EXISTS idx_transactions_token_address ON transactions(token_address);
CREATE INDEX IF NOT EXISTS idx_transactions_timestamp ON transactions(timestamp);

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_transactions_from_timestamp ON transactions(from_address, timestamp);
CREATE INDEX IF NOT EXISTS idx_transactions_token_timestamp ON transactions(token_address, timestamp);
CREATE INDEX IF NOT EXISTS idx_transactions_from_token_timestamp ON transactions(from_address, token_address, timestamp);

-- Add foreign key constraint to tokens table
ALTER TABLE transactions
ADD CONSTRAINT fk_transactions_token
FOREIGN KEY (token_address) REFERENCES tokens(contract_address);