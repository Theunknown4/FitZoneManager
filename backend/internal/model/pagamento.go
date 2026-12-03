package model

import "time"

type Pagamento struct {
	IDPagamento     int       `json:"id_pagamento"`
	IDAbbonamento   int       `json:"id_abbonamento"`
	MetodoPagamento string    `json:"metodo_pagamento"`
	Importo         float64   `json:"importo"`
	DataPagamento   time.Time `json:"data_pagamento"`
}
