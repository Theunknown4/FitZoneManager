package interfaces

import (
	"context"

	"github.com/theunknown43/fitzonemanager/internal/model"
)

type ClienteRepository interface {
	GetByID(ctx context.Context, id int) (*model.Cliente, error)
	GetByEmail(ctx context.Context, email string) (*model.Cliente, error)
	GetAll(ctx context.Context, filter *model.ClienteFilter) ([]model.Cliente, error)
	Create(ctx context.Context, cliente *model.Cliente) error
	Update(ctx context.Context, cliente *model.Cliente) error
	Delete(ctx context.Context, id int) error
}
