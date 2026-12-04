package interfaces

import (
	"context"

	"github.com/Theunknown43/FitZoneManager/internal/model"
)

type AbbonamentoRepository interface {
	GetByID(ctx context.Context, id int) (*model.Abbonamento, error)
	GetAll(ctx context.Context) ([]model.Abbonamento, error)
	Create(ctx context.Context, abbonamento *model.Abbonamento) error
	Update(ctx context.Context, abbonamento *model.Abbonamento) error
	Delete(ctx context.Context, id int) error
}
