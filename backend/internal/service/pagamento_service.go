package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/theunknown43/fitzonemanager/internal/model/pagamento"
	repository "github.com/theunknown43/fitzonemanager/internal/repository/interfaces"
)

var ErrPagamentoNotFound = errors.New("Pagamento not found")

type PagamentoService struct {
	repo repository.PagamentoRepository
}

func NewPagamentoService(repo repository.PagamentoRepository) *PagamentoService {
	return &PagamentoService{
		repo: repo,
	}
}

func (s *PagamentoService) GetByID(ctx context.Context, id int) (*pagamento.Pagamento, error) {
	pagamento, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if pagamento == nil {
		return nil, ErrPagamentoNotFound
	}
	return pagamento, nil
}

func (s *PagamentoService) GetAllByClienteID(ctx context.Context, id int) ([]pagamento.Pagamento, error) {
	pagamento, err := s.repo.GetAllByClienteID(ctx, id)
	if err != nil {
		return nil, err
	}
	if pagamento == nil {
		return nil, ErrPagamentoNotFound
	}

	return pagamento, nil
}

func (s *PagamentoService) GetAll(ctx context.Context) ([]pagamento.Pagamento, error) {
	return s.repo.GetAll(ctx)
}

func (s *PagamentoService) Create(ctx context.Context, pagamento *pagamento.Pagamento) error {
	err := s.repo.Create(ctx, pagamento)
	if isInvalidReferenceError(err) {
		return ErrInvalidReference
	}
	return err
}

func (s *PagamentoService) Update(ctx context.Context, pagamento *pagamento.Pagamento) error {
	err := s.repo.Update(ctx, pagamento)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPagamentoNotFound
	}
	if isInvalidReferenceError(err) {
		return ErrInvalidReference
	}
	return err
}

func (s *PagamentoService) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrPagamentoNotFound
	}
	return err
}
