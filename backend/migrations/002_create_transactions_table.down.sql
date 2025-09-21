-- Drop transactions table
ALTER TABLE transactions DROP CONSTRAINT IF EXISTS fk_transactions_token;

DROP INDEX IF EXISTS idx_transactions_from_token_timestamp;
DROP INDEX IF EXISTS idx_transactions_token_timestamp;
DROP INDEX IF EXISTS idx_transactions_from_timestamp;
DROP INDEX IF EXISTS idx_transactions_timestamp;
DROP INDEX IF EXISTS idx_transactions_token_address;
DROP INDEX IF EXISTS idx_transactions_to_address;
DROP INDEX IF EXISTS idx_transactions_from_address;
DROP INDEX IF EXISTS idx_transactions_block_number;
DROP INDEX IF EXISTS idx_transactions_tx_hash;

DROP TABLE IF EXISTS transactions;