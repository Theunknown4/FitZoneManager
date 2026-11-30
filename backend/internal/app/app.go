package app

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/Theunknown43/FitZoneManager/internal/config"
	"github.com/Theunknown43/FitZoneManager/internal/database"
)

type App struct {
	server *http.Server
	db     *sql.DB
	cfg    config.Config
}

func New(ctx context.Context, configPath string) (*App, error) {
	// 1. Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Loading configuration:\n\t %w\n", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("[ERROR] Invalid configuration:\n\t %w\n", err)
	}
	// 2. Open the selected database
	db, err := database.Open(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Initialising database:\n\t %w\n", err)
	}
	print(db.Exec("SELECT * FROM Clienti;"))
	// 3. Initialise repositories
	// 4. Initialise services
	// 5. Initialise handlers
	// 6. Initialise HTTP server
	return &App{cfg: cfg}, nil
}

func (a *App) Run() error {
	return nil
}

func (a *App) Close() error {
	if a.db != nil {
		return a.db.Close()
	}
	return nil
}
