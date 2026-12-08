package interfaces

import (
	"context"

	"github.com/theunknown43/fitzonemanager/internal/model"
)

type PagamentoRepository interface {
	GetByID(ctx context.Context, id int) (*model.Pagamento, error)
	GetAllByClienteID(ctx context.Context, id int) ([]model.Pagamento, error)
	GetAll(ctx context.Context) ([]model.Pagamento, error)
	Create(ctx context.Context, pagamento *model.Pagamento) error
	Update(ctx context.Context, pagamento *model.Pagamento) error
	Delete(ctx context.Context, id int) error
}
