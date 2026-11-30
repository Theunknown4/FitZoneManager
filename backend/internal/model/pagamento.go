package model

type Pagamento struct {
	IDPagamento     int     `json:"id_pagamento"`
	IDAbbonamento   int     `json:"id_abbonamento"`
	MetodoPagamento string  `json:"metodo_pagamento"`
	Importo         float64 `json:"importo"`
	DataPagamento   string  `json:"data_pagamento"`
}
