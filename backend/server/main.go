package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/go-sql-driver/mysql"
)

var db *sql.DB

type Cliente struct {
	ID             int64
	Nome           string
	Cognome        string
	Email          string
	DataNascita    string
	DataIscrizione string
	NumeroTelefono string
}

func main() {
	cfg := mysql.NewConfig()
	cfg.User = "root"
	cfg.Passwd = ""
	cfg.Net = "tcp"
	cfg.Addr = "127.0.0.1:3306"
	cfg.DBName = "gestionalepalestra"

	var err error
	db, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal(err)
	}

	pingErr := db.Ping()
	if pingErr != nil {
		log.Fatal(pingErr)
	}
	fmt.Println("Connected!")

	clienti, err := clientsByName("Ritesh")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Clients found: %v\n", clienti)
}

func clientsByName(name string) ([]Cliente, error) {
	var clienti []Cliente

	rows, err := db.Query("SELECT * FROM clienti WHERE clienti.nome = ?", name)
	if err != nil {
		return nil, fmt.Errorf("clientsByName %q: %v", name, err)
	}
	defer rows.Close()

	for rows.Next() {
		var cliente Cliente
		if err := rows.Scan(&cliente.ID, &cliente.Nome, &cliente.Cognome, &cliente.Email, &cliente.DataNascita, &cliente.DataIscrizione, &cliente.NumeroTelefono); err != nil {
			return nil, fmt.Errorf("clientsByName %q: %v", name, err)
		}
		clienti = append(clienti, cliente)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("clientiByNome %q: %v", name, err)
	}
	return clienti, err
}
