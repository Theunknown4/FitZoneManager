package interfaces

import (
	"context"

	"github.com/theunknown43/fitzonemanager/internal/model/abbonamento"
)

type AbbonamentoRepository interface {
	GetByID(ctx context.Context, id int) (*abbonamento.Abbonamento, error)
	GetAll(ctx context.Context, filter *abbonamento.AbbonamentoFilter) ([]abbonamento.Abbonamento, error)
	Create(ctx context.Context, abbonamento *abbonamento.Abbonamento) error
	Update(ctx context.Context, abbonamento *abbonamento.Abbonamento) error
	Delete(ctx context.Context, id int) error
}
