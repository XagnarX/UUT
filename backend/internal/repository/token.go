package repository

import (
	"database/sql"
	"strings"

	"bsc-erc20-monitor/internal/model"
)

type TokenRepository struct {
	db *Database
}

func NewTokenRepository(db *Database) *TokenRepository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) GetAll() ([]model.Token, error) {
	query := `
		SELECT id, contract_address, symbol, name, decimals, is_active, created_at, updated_at
		FROM tokens
		ORDER BY created_at DESC
	`

	rows, err := r.db.GetDB().Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []model.Token
	for rows.Next() {
		var token model.Token
		err := rows.Scan(
			&token.ID,
			&token.ContractAddress,
			&token.Symbol,
			&token.Name,
			&token.Decimals,
			&token.IsActive,
			&token.CreatedAt,
			&token.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}

	return tokens, rows.Err()
}

func (r *TokenRepository) GetByID(id int) (*model.Token, error) {
	query := `
		SELECT id, contract_address, symbol, name, decimals, is_active, created_at, updated_at
		FROM tokens
		WHERE id = $1
	`

	var token model.Token
	err := r.db.GetDB().QueryRow(query, id).Scan(
		&token.ID,
		&token.ContractAddress,
		&token.Symbol,
		&token.Name,
		&token.Decimals,
		&token.IsActive,
		&token.CreatedAt,
		&token.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &token, nil
}

func (r *TokenRepository) GetByContractAddress(address string) (*model.Token, error) {
	query := `
		SELECT id, contract_address, symbol, name, decimals, is_active, created_at, updated_at
		FROM tokens
		WHERE LOWER(contract_address) = LOWER($1)
	`

	var token model.Token
	err := r.db.GetDB().QueryRow(query, address).Scan(
		&token.ID,
		&token.ContractAddress,
		&token.Symbol,
		&token.Name,
		&token.Decimals,
		&token.IsActive,
		&token.CreatedAt,
		&token.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &token, nil
}

func (r *TokenRepository) GetActiveTokens() ([]model.Token, error) {
	query := `
		SELECT id, contract_address, symbol, name, decimals, is_active, created_at, updated_at
		FROM tokens
		WHERE is_active = true
		ORDER BY created_at DESC
	`

	rows, err := r.db.GetDB().Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []model.Token
	for rows.Next() {
		var token model.Token
		err := rows.Scan(
			&token.ID,
			&token.ContractAddress,
			&token.Symbol,
			&token.Name,
			&token.Decimals,
			&token.IsActive,
			&token.CreatedAt,
			&token.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}

	return tokens, rows.Err()
}

func (r *TokenRepository) Create(token *model.Token) error {
	query := `
		INSERT INTO tokens (contract_address, symbol, name, decimals, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.GetDB().QueryRow(
		query,
		token.ContractAddress,
		token.Symbol,
		token.Name,
		token.Decimals,
		token.IsActive,
	).Scan(&token.ID, &token.CreatedAt, &token.UpdatedAt)

	return err
}

func (r *TokenRepository) Update(id int, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}

	setParts := make([]string, 0, len(updates)+1)
	args := make([]interface{}, 0, len(updates)+2)
	argIndex := 1

	for column, value := range updates {
		setParts = append(setParts, column+" = $"+string(rune('0'+argIndex)))
		args = append(args, value)
		argIndex++
	}

	setParts = append(setParts, "updated_at = CURRENT_TIMESTAMP")
	args = append(args, id)

	query := "UPDATE tokens SET " + strings.Join(setParts, ", ") + " WHERE id = $" + string(rune('0'+argIndex))

	_, err := r.db.GetDB().Exec(query, args...)
	return err
}

func (r *TokenRepository) Delete(id int) error {
	query := "DELETE FROM tokens WHERE id = $1"
	_, err := r.db.GetDB().Exec(query, id)
	return err
}

func (r *TokenRepository) SetActive(id int, active bool) error {
	query := "UPDATE tokens SET is_active = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2"
	_, err := r.db.GetDB().Exec(query, active, id)
	return err
}