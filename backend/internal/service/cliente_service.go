package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Theunknown43/FitZoneManager/internal/model"
	repository "github.com/Theunknown43/FitZoneManager/internal/repository/interfaces"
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

func (s *ClienteService) GetByID(ctx context.Context, id int) (*model.Cliente, error) {
	cliente, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if cliente == nil {
		return nil, ErrClienteNotFound
	}
	return cliente, nil
}

func (s *ClienteService) GetAll(ctx context.Context) ([]model.Cliente, error) {
	return s.repo.GetAll(ctx)
}

func (s *ClienteService) Create(ctx context.Context, cliente *model.Cliente) error {
	return s.repo.Create(ctx, cliente)
}

func (s *ClienteService) Update(ctx context.Context, cliente *model.Cliente) error {
	err := s.repo.Update(ctx, cliente)
	if errors.Is(err, ErrClienteNotFound) {
		return ErrClienteNotFound
	}
	return err
}

func (s *ClienteService) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrClienteNotFound
	}
	return err
}
