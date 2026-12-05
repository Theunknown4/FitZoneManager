package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Theunknown43/FitZoneManager/internal/model"
)

type PagamentoRepository struct {
	db *sql.DB
}

func NewPagamentoRepository(db *sql.DB) *PagamentoRepository {
	return &PagamentoRepository{
		db: db,
	}
}

func (r *PagamentoRepository) GetByID(ctx context.Context, id int) (*model.Pagamento, error) {
	query := `
		SELECT 
			id_pagamento,
			id_abbonamento,
			metodo_pagamento,
			importo,
			data_pagamento 
		FROM pagamenti
		WHERE id_pagamento = ?`

	var pagamento model.Pagamento

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&pagamento.IDPagamento,
		&pagamento.IDAbbonamento,
		&pagamento.MetodoPagamento,
		&pagamento.Importo,
		&pagamento.DataPagamento,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("[ERROR] Getting pagamento: %w", err)
	}

	return &pagamento, nil
}

func (r *PagamentoRepository) GetAllByClienteID(ctx context.Context, id int) ([]model.Pagamento, error) {
	query := `
		SELECT 
			pagamenti.id_pagamento,
			pagamenti.id_abbonamento,
			pagamenti.metodo_pagamento,
			pagamenti.importo,
			pagamenti.data_pagamento
		FROM pagamenti
		JOIN abbonamenti ON abbonamenti.id_abbonamento = pagamenti.id_abbonamento
		WHERE abbonamenti.id_cliente = ?;
	`
	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Querying pagamento by id_cliente: %w", err)
	}
	defer rows.Close()

	pagamenti := make([]model.Pagamento, 0)

	for rows.Next() {
		var pagamento model.Pagamento

		err := rows.Scan(
			&pagamento.IDPagamento,
			&pagamento.IDAbbonamento,
			&pagamento.MetodoPagamento,
			&pagamento.Importo,
			&pagamento.DataPagamento,
		)

		if err != nil {
			return nil, fmt.Errorf("[ERROR] Scanning pagamento: %w", err)
		}
		pagamenti = append(pagamenti, pagamento)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[ERROR] Iterating pagamenti: %w", err)
	}

	return pagamenti, nil
}

func (r *PagamentoRepository) GetAll(ctx context.Context) ([]model.Pagamento, error) {
	query := `
		SELECT
			id_pagamento,
			id_abbonamento,
			metodo_pagamento,
			importo,
			data_pagamento
		FROM pagamenti`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Querying pagamento: %w", err)
	}
	defer rows.Close()

	pagamenti := make([]model.Pagamento, 0)

	for rows.Next() {
		var pagamento model.Pagamento

		err := rows.Scan(
			&pagamento.IDPagamento,
			&pagamento.IDAbbonamento,
			&pagamento.MetodoPagamento,
			&pagamento.Importo,
			&pagamento.DataPagamento,
		)

		if err != nil {
			return nil, fmt.Errorf("[ERROR] Scanning pagamento: %w", err)
		}
		pagamenti = append(pagamenti, pagamento)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[ERROR] Iterating pagamenti: %w", err)
	}

	return pagamenti, nil
}

func (r *PagamentoRepository) Create(ctx context.Context, pagamento *model.Pagamento) error {
	query := `
		INSERT INTO pagamenti (
			id_abbonamento,
			metodo_pagamento,
			importo,
			data_pagamento
		)
		VALUES (?, ?, ?, ?);
	`

	// TODO: Fix the query
	result, err := r.db.ExecContext(
		ctx,
		query,
		pagamento.IDAbbonamento,
		pagamento.MetodoPagamento,
		pagamento.Importo,
		pagamento.DataPagamento,
	)

	if err != nil {
		return fmt.Errorf("[ERROR] Creating pagamento: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("[ERROR] Getting inserted ID: %w", err)
	}

	pagamento.IDPagamento = int(id)

	return nil

}

func (r *PagamentoRepository) Update(ctx context.Context, pagamento *model.Pagamento) error {
	query := `
		UPDATE pagamenti
			SET 
				id_abbonamento = ?,
				metodo_pagamento = ?,
				importo = ?,
				data_pagamento = ?
			WHERE id_pagamento = ?
		`

	//TODO: Fix the query
	result, err := r.db.ExecContext(
		ctx,
		query,
		pagamento.IDAbbonamento,
		pagamento.MetodoPagamento,
		pagamento.Importo,
		pagamento.DataPagamento,
		pagamento.IDPagamento,
	)

	if err != nil {
		return fmt.Errorf("[ERROR] Updating pagamento: %w", err)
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

func (r *PagamentoRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM pagamenti WHERE id_pagamento = ?`

	// TODO: Fix query
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("[ERROR] Deleting pagamento: %w", err)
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
