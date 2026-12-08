package interfaces

import (
	"context"

	"github.com/theunknown43/fitzonemanager/internal/model/cliente"
)

type ClienteRepository interface {
	GetByID(ctx context.Context, id int) (*cliente.Cliente, error)
	GetByEmail(ctx context.Context, email string) (*cliente.Cliente, error)
	GetAll(ctx context.Context, filter *cliente.ClienteFilter) ([]cliente.Cliente, error)
	Create(ctx context.Context, cliente *cliente.Cliente) error
	Update(ctx context.Context, cliente *cliente.Cliente) error
	Delete(ctx context.Context, id int) error
}
