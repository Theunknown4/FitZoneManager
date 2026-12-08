package abbonamento

import "time"

type Abbonamento struct {
	IDAbbonamento int       `json:"id_abbonamento"`
	IDCliente     int       `json:"id_cliente"`
	DataScadenza  time.Time `json:"data_scadenza"`
	DataInizio    time.Time `json:"data_inizio"`
	Tipo          string    `json:"tipo"`
}
