package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/theunknown43/fitzonemanager/internal/model/abbonamento"
	repository "github.com/theunknown43/fitzonemanager/internal/repository/interfaces"
)

var ErrAbbonamentoNotFound = errors.New("Abbonamento non trovato")

type AbbonamentoService struct {
	repo repository.AbbonamentoRepository
}

func NewAbbonamentoService(repo repository.AbbonamentoRepository) *AbbonamentoService {
	return &AbbonamentoService{
		repo: repo,
	}
}

func (a *AbbonamentoService) GetByID(ctx context.Context, id int) (*model.Abbonamento, error) {
	abbonamento, err := a.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if abbonamento == nil {
		return nil, ErrAbbonamentoNotFound
	}
	return abbonamento, nil
}
func (a *AbbonamentoService) GetAll(ctx context.Context) ([]abbonamento.Abbonamento, error) {
	return a.repo.GetAll(ctx)
}
func (a *AbbonamentoService) Create(ctx context.Context, abbonamento *abbonamento.Abbonamento) error {
	err := a.repo.Create(ctx, abbonamento)

	if isInvalidReferenceError(err) {
		return ErrInvalidReference
	}
	return err
}
func (a *AbbonamentoService) Update(ctx context.Context, abbonamento *abbonamento.Abbonamento) error {
	err := a.repo.Update(ctx, abbonamento)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAbbonamentoNotFound
	}
	if isInvalidReferenceError(err) {
		return ErrInvalidReference
	}
	return err
}
func (a *AbbonamentoService) Delete(ctx context.Context, id int) error {
	err := a.repo.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrAbbonamentoNotFound
	}
	if isInvalidReferenceError(err) {
		return ErrResourceInUse
	}
	return err
}
