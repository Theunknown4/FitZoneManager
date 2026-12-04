package dtos

import (
	"fmt"
	"strings"
	"time"

	"github.com/Theunknown43/FitZoneManager/internal/model"
)

type ClienteRequest struct {
	Nome           string `json:"nome" binding:"required"`
	Cognome        string `json:"cognome" binding:"required"`
	Email          string `json:"email" binding:"required,email"`
	DataNascita    string `json:"data_nascita" binding:"required"`
	DataIscrizione string `json:"data_iscrizione" binding:"required"`
	NumeroTelefono string `json:"numero_telefono" binding:"required"`
}

func (r ClienteRequest) ToModel() (model.Cliente, error) {
	nome := strings.TrimSpace(r.Nome)
	cognome := strings.TrimSpace(r.Cognome)
	telefono := strings.TrimSpace(r.NumeroTelefono)
	if nome == "" || cognome == "" || telefono == "" {
		return model.Cliente{}, fmt.Errorf("nome, cognome, and numero_telefono are required")
	}

	nascita, err := time.Parse(time.DateOnly, r.DataNascita)
	if err != nil {
		return model.Cliente{}, fmt.Errorf("data_nascita must use YYYY-MM-DD")
	}
	println(r.DataIscrizione)
	iscrizione, err := time.Parse(time.DateOnly, r.DataIscrizione)
	if err != nil {
		return model.Cliente{}, fmt.Errorf("data_iscrizione must use YYYY-MM-DD")
	}
	if !nascita.Before(iscrizione) {
		return model.Cliente{}, fmt.Errorf("data_nascita must be before data_iscrizione")
	}
	return model.Cliente{
		Nome:           nome,
		Cognome:        cognome,
		Email:          strings.ToLower(strings.TrimSpace(r.Email)),
		DataNascita:    nascita,
		DataIscrizione: iscrizione,
		NumeroTelefono: telefono,
	}, nil
}
