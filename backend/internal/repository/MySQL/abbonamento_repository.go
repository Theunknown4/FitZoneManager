package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/theunknown43/fitzonemanager/internal/model/abbonamento"
)

type AbbonamentoRepository struct {
	db *sql.DB
}

func NewAbbonamentoRepository(db *sql.DB) *AbbonamentoRepository {
	return &AbbonamentoRepository{
		db: db,
	}
}

func (a *AbbonamentoRepository) GetByID(ctx context.Context, id int) (*abbonamento.Abbonamento, error) {
	query := `SELECT id_abbonamento, id_cliente, data_scadenza, data_inizio, tipo FROM abbonamenti WHERE id_abbonamento = ?`

	var abbonamento abbonamento.Abbonamento

	err := a.db.QueryRowContext(ctx, query, id).Scan(
		&abbonamento.IDAbbonamento,
		&abbonamento.IDCliente,
		&abbonamento.DataScadenza,
		&abbonamento.DataInizio,
		&abbonamento.Tipo,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("[ERROR] Getting Abbonamento: %w", err)
	}
	return &abbonamento, nil
}
func (a *AbbonamentoRepository) GetAll(ctx context.Context) ([]abbonamento.Abbonamento, error) {
	query := `SELECT id_abbonamento, id_cliente, data_scadenza, data_inizio, tipo FROM abbonamenti`

	rows, err := a.db.QueryContext(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("[ERROR] Querying abbonamento: %w", err)
	}
	defer rows.Close()

	abbonamenti := make([]abbonamento.Abbonamento, 0)

	for rows.Next() {
		var Abbonamento abbonamento.Abbonamento

		err := rows.Scan(
			&Abbonamento.IDAbbonamento,
			&Abbonamento.IDCliente,
			&Abbonamento.DataScadenza,
			&Abbonamento.DataInizio,
			&Abbonamento.Tipo,
		)

		if err != nil {
			return nil, fmt.Errorf("[ERROR] Scanning abbonamento: %w", err)
		}
		abbonamenti = append(abbonamenti, Abbonamento)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[ERROR] Iterating abbonamenti: %w", err)
	}
	return abbonamenti, nil
}
func (a *AbbonamentoRepository) GetValid(ctx context.Context) ([]abbonamento.Abbonamento, error) {
	query := `SELECT id_abbonamento, id_cliente, data_scadenza, data_inizio, tipo FROM abbonamenti WHERE data_scadenza > CURRENT_DATE();`

	rows, err := a.db.QueryContext(ctx, query)

	if err != nil {
		return nil, fmt.Errorf("[ERROR] Querying abbonamento: %w", err)
	}
	defer rows.Close()

	abbonamenti := make([]abbonamento.Abbonamento, 0)

	for rows.Next() {
		var Abbonamento abbonamento.Abbonamento

		err := rows.Scan(
			&Abbonamento.IDAbbonamento,
			&Abbonamento.IDCliente,
			&Abbonamento.DataScadenza,
			&Abbonamento.DataInizio,
			&Abbonamento.Tipo,
		)

		if err != nil {
			return nil, fmt.Errorf("[ERROR] Scanning abbonamento: %w", err)
		}
		abbonamenti = append(abbonamenti, Abbonamento)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[ERROR] Iterating abbonamenti: %w", err)
	}
	return abbonamenti, nil
}
func (a *AbbonamentoRepository) Create(ctx context.Context, abbonamento *abbonamento.Abbonamento) error {
	query := `INSERT INTO abbonamenti (id_cliente, data_scadenza, data_inizio, tipo) VALUES (?, ?, ?, ?)`

	result, err := a.db.ExecContext(
		ctx,
		query,
		abbonamento.IDCliente,
		abbonamento.DataScadenza,
		abbonamento.DataInizio,
		abbonamento.Tipo,
	)

	if err != nil {
		return fmt.Errorf("[ERROR] Creating abbonamento: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("[ERROR] Getting inserted ID: %w", err)
	}

	abbonamento.IDAbbonamento = int(id)

	return nil
}
func (a *AbbonamentoRepository) Update(ctx context.Context, abbonamento *abbonamento.Abbonamento) error {
	query := `UPDATE abbonamenti SET id_cliente = ?, data_scadenza = ?, data_inizio = ?, tipo = ? WHERE id_abbonamento = ?`

	result, err := a.db.ExecContext(
		ctx,
		query,
		abbonamento.IDCliente,
		abbonamento.DataScadenza,
		abbonamento.DataInizio,
		abbonamento.Tipo,
		abbonamento.IDAbbonamento,
	)

	if err != nil {
		return fmt.Errorf("[ERROR] Updating abbonamenti: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
func (a *AbbonamentoRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM abbonamenti WHERE id_abbonamento = ?`

	result, err := a.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("[ERROR] Deleting abbonamento: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
