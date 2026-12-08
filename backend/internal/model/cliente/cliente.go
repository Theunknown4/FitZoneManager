package cliente

import "time"

type Cliente struct {
	IDCliente      int       `json:"id_cliente"`
	Nome           string    `json:"nome"`
	Cognome        string    `json:"cognome"`
	Email          string    `json:"email"`
	PasswordHash   string    `json:"-"`
	DataNascita    time.Time `json:"data_nascita"`
	DataIscrizione time.Time `json:"data_iscrizione"`
	NumeroTelefono string    `json:"numero_telefono"`
}
