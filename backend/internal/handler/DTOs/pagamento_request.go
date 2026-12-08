package dtos

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/theunknown43/fitzonemanager/internal/model/pagamento"
)

type PagamentoRequest struct {
	IDAbbonamento   int    `json:"id_abbonamento" binding:"required,gt=0"`
	MetodoPagamento string `json:"metodo_pagamento" binding:"required"`
	Importo         string `json:"importo" binding:"required"`
	DataPagamento   string `json:"data_pagamento" binding:"required"`
}

func (r PagamentoRequest) ToModel() (pagamento.Pagamento, error) {
	metodo := strings.ToLower(strings.TrimSpace(r.MetodoPagamento))
	switch metodo {
	case "contanti", "carta", "bonifico":
	default:
		return pagamento.Pagamento{}, fmt.Errorf("metodo_pagamento must be contanti, carta, or bonifico")
	}

	importo, err := decimal.NewFromString(r.Importo)
	if err != nil {
		return pagamento.Pagamento{}, fmt.Errorf("importo mus be a decimal string")
	}
	if !importo.IsPositive() {
		return pagamento.Pagamento{}, fmt.Errorf("importo must be greater than zero")
	}

	if importo.Exponent() < -2 {
		return pagamento.Pagamento{}, fmt.Errorf("importo cannot have more than two decimal places")
	}

	dataPagamento, err := time.Parse(time.DateOnly, r.DataPagamento)
	if err != nil {
		return pagamento.Pagamento{}, fmt.Errorf("data_pagamento must use YYYY-MM-DD")
	}
	return pagamento.Pagamento{
		IDAbbonamento:   r.IDAbbonamento,
		MetodoPagamento: metodo,
		Importo:         importo,
		DataPagamento:   dataPagamento,
	}, nil
}
