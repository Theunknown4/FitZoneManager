package interfaces

import (
	"context"

	"github.com/theunknown43/fitzonemanager/internal/model/pagamento"
)

type PagamentoRepository interface {
	GetByID(ctx context.Context, id int) (*pagamento.Pagamento, error)
	GetAllByClienteID(ctx context.Context, id int) ([]pagamento.Pagamento, error)
	GetAll(ctx context.Context) ([]pagamento.Pagamento, error)
	Create(ctx context.Context, pagamento *pagamento.Pagamento) error
	Update(ctx context.Context, pagamento *pagamento.Pagamento) error
	Delete(ctx context.Context, id int) error
}
