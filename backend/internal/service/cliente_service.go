package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/theunknown43/fitzonemanager/internal/model/cliente"
	repository "github.com/theunknown43/fitzonemanager/internal/repository/interfaces"
)

var ErrClienteNotFound = errors.New("Cliente not found")

type ClienteService struct {
	repo repository.ClienteRepository
}

func NewClienteService(repo repository.ClienteRepository) *ClienteService {
	return &ClienteService{
		repo: repo,
	}
}

func (s *ClienteService) GetByID(ctx context.Context, id int) (*cliente.Cliente, error) {
	cliente, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if cliente == nil {
		return nil, ErrClienteNotFound
	}
	return cliente, nil
}

func (s *ClienteService) GetAll(ctx context.Context, filter *cliente.ClienteFilter) ([]cliente.Cliente, error) {
	return s.repo.GetAll(ctx, filter)
}

func (s *ClienteService) Create(ctx context.Context, cliente *cliente.Cliente) error {
	existing, err := s.repo.GetByEmail(ctx, cliente.Email)

	if err != nil {
		return err
	}
	if existing != nil {
		return ErrClienteAlreadyExists
	}
	if err := s.repo.Create(ctx, cliente); isDuplicateError(err) {
		return ErrClienteAlreadyExists
	} else {
		return err
	}
}

func (s *ClienteService) Update(ctx context.Context, cliente *cliente.Cliente) error {
	err := s.repo.Update(ctx, cliente)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrClienteNotFound
	}
	if isDuplicateError(err) {
		return ErrClienteAlreadyExists
	}
	return err
}

func (s *ClienteService) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrClienteNotFound
	}
	if isReferencedError(err) {
		return ErrResourceInUse
	}
	return err
}
