package pagamento

import (
	"time"

	"github.com/shopspring/decimal"
)

type Pagamento struct {
	IDPagamento     int             `json:"id_pagamento"`
	IDAbbonamento   int             `json:"id_abbonamento"`
	MetodoPagamento string          `json:"metodo_pagamento"`
	Importo         decimal.Decimal `json:"importo"`
	DataPagamento   time.Time       `json:"data_pagamento"`
}
