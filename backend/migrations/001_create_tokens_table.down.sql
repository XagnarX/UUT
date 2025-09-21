-- Drop tokens table
DROP INDEX IF EXISTS idx_tokens_is_active;
DROP INDEX IF EXISTS idx_tokens_contract_address;
DROP TABLE IF EXISTS tokens;