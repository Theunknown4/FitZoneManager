package mysql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/theunknown43/fitzonemanager/internal/model"
)

type ClienteRepository struct {
	db *sql.DB
}

func NewClienteRepository(db *sql.DB) *ClienteRepository {
	return &ClienteRepository{
		db: db,
	}
}

func (r *ClienteRepository) GetByID(ctx context.Context, id int) (*model.Cliente, error) {
	query := `
		SELECT 
			id_cliente,
			nome,
			cognome,
			email,
			data_nascita,
			data_iscrizione,
			numero_telefono 
			FROM Clienti
		WHERE id_cliente = ?`

	var cliente model.Cliente

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&cliente.IDCliente,
		&cliente.Nome,
		&cliente.Cognome,
		&cliente.Email,
		&cliente.DataNascita,
		&cliente.DataIscrizione,
		&cliente.NumeroTelefono,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}

		return nil, fmt.Errorf("[ERROR] Getting cliente: %w", err)
	}

	return &cliente, nil
}

func (r *ClienteRepository) GetByEmail(ctx context.Context, email string) (*model.Cliente, error) {
	query := `
		SELECT
			id_cliente,
			nome,
			cognome,
			email,
			data_nascita,
			data_iscrizione,
			numero_telefono
		FROM Clienti
		WHERE email = ?`

	var cliente model.Cliente
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&cliente.IDCliente,
		&cliente.Nome,
		&cliente.Cognome,
		&cliente.Email,
		&cliente.DataNascita,
		&cliente.DataIscrizione,
		&cliente.NumeroTelefono,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("getting cliente by email: %w", err)
	}
	return &cliente, nil
}

func (r *ClienteRepository) GetAll(ctx context.Context, filter *model.ClienteFilter) ([]model.Cliente, error) {
	query := `SELECT id_cliente, nome, cognome, email, data_nascita, data_iscrizione, numero_telefono FROM Clienti`
	filtering := false

	if filter.Nome != "" {
		query = fmt.Sprintf("%s WHERE clienti.nome = \"%s\"", query, filter.Nome)
		filtering = true
	}
	if filter.Cognome != "" {
		if filtering {
			query = fmt.Sprintf("%s AND", query)
		} else {
			query = fmt.Sprintf("%s WHERE", query)
		}
		query = fmt.Sprintf("%s clienti.cognome = \"%s\"", query, filter.Cognome)
	}
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Querying clienti: %w", err)
	}
	defer rows.Close()

	clienti := make([]model.Cliente, 0)

	for rows.Next() {
		var cliente model.Cliente

		err := rows.Scan(
			&cliente.IDCliente,
			&cliente.Nome,
			&cliente.Cognome,
			&cliente.Email,
			&cliente.DataNascita,
			&cliente.DataIscrizione,
			&cliente.NumeroTelefono,
		)

		if err != nil {
			return nil, fmt.Errorf("[ERROR] Scanning cliente: %w", err)
		}
		clienti = append(clienti, cliente)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("[ERROR] Iterating clienti: %w", err)
	}

	return clienti, nil
}

func (r *ClienteRepository) Create(ctx context.Context, cliente *model.Cliente) error {
	query := `
		INSERT INTO Clienti (
			nome,
			cognome,
			email,
			data_nascita,
			data_iscrizione,
			numero_telefono
		)
		VALUES (?, ?, ?, ?, ?, ?);
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		cliente.Nome,
		cliente.Cognome,
		cliente.Email,
		cliente.DataNascita,
		cliente.DataIscrizione,
		cliente.NumeroTelefono,
	)

	if err != nil {
		return fmt.Errorf("[ERROR] Creating cliente: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("[ERROR] Getting inserted ID: %w", err)
	}

	cliente.IDCliente = int(id)

	return nil

}

func (r *ClienteRepository) Update(ctx context.Context, cliente *model.Cliente) error {
	query := `
		UPDATE Clienti
			SET 
				nome = ?,
				cognome = ?,
				email = ?,
				data_nascita = ?,
				data_iscrizione = ?,
				numero_telefono = ?
			WHERE id_cliente = ?
		`

	result, err := r.db.ExecContext(
		ctx,
		query,
		cliente.Nome,
		cliente.Cognome,
		cliente.Email,
		cliente.DataNascita,
		cliente.DataIscrizione,
		cliente.NumeroTelefono,
		cliente.IDCliente,
	)

	if err != nil {
		return fmt.Errorf("[ERROR] Updating cliente: %w", err)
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

func (r *ClienteRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM Clienti WHERE id_cliente = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("[ERROR] Deleting cliente: %w", err)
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
