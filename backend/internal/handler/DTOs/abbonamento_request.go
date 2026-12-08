package dtos

import (
	"fmt"
	"strings"
	"time"

	"github.com/theunknown43/fitzonemanager/internal/model/abbonamento"
)

type AbbonamentoRequest struct {
	IDCliente    int    `json:"id_cliente" binding:"required,gt=0"`
	DataScadenza string `json:"data_scadenza" binding:"required"`
	DataInizio   string `json:"data_inizio" binding:"required"`
	Tipo         string `json:"tipo" binding:"required"`
}

func (r AbbonamentoRequest) ToModel() (abbonamento.Abbonamento, error) {
	inizio, err := time.Parse(time.DateOnly, r.DataInizio)
	if err != nil {
		return abbonamento.Abbonamento{}, fmt.Errorf("data_inizio must use YYYY-MM-DD")
	}
	scadenza, err := time.Parse(time.DateOnly, r.DataScadenza)
	if err != nil {
		return abbonamento.Abbonamento{}, fmt.Errorf("data_scadenza must use YYYY-MM-DD")
	}
	if !scadenza.After(inizio) {
		return abbonamento.Abbonamento{}, fmt.Errorf("data_scadenza must be after data_inizio")
	}

	tipo := strings.ToLower(strings.TrimSpace(r.Tipo))
	switch tipo {
	case "mensile", "trimestrale", "annuale":
	default:
		return abbonamento.Abbonamento{}, fmt.Errorf("tipo must be mensile, trimestrale, or annuale")
	}

	return abbonamento.Abbonamento{
		IDCliente:    r.IDCliente,
		DataInizio:   inizio,
		DataScadenza: scadenza,
		Tipo:         tipo,
	}, nil
}
