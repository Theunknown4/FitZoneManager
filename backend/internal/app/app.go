package app

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"

	"github.com/Theunknown43/FitZoneManager/internal/config"
	"github.com/Theunknown43/FitZoneManager/internal/database"
	"github.com/Theunknown43/FitZoneManager/internal/handler"
	mysql "github.com/Theunknown43/FitZoneManager/internal/repository/MySQL"
	"github.com/Theunknown43/FitZoneManager/internal/server"
	"github.com/Theunknown43/FitZoneManager/internal/service"
	"github.com/gin-gonic/gin"
)

type App struct {
	server *http.Server
	db     *sql.DB
	cfg    config.Config
}

func New(ctx context.Context, configPath string) (*App, error) {
	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Loading configuration:\n\t %w\n", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("[ERROR] Invalid configuration:\n\t %w\n", err)
	}

	// Open the selected database
	db, err := database.Open(ctx, cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] Initialising database:\n\t %w\n", err)
	}

	// Initialise repositories
	abbonamentoRepo := mysql.NewAbbonamentoRepository(db)
	clienteRepo := mysql.NewClienteRepository(db)
	pagamentoRepo := mysql.NewPagamentoRepository(db)

	// Initialise services
	abbonamentoService := service.NewAbbonamentoService(abbonamentoRepo)
	clienteService := service.NewClienteService(clienteRepo)
	pagamentoService := service.NewPagamentoService(pagamentoRepo)

	// Initialise handlers
	healthHandler := handler.NewHealthHandler(db)
	abbonamentoHandler := handler.NewAbbonamentoService(abbonamentoService)
	clienteHandler := handler.NewClienteService(clienteService)
	pagamentoHandler := handler.NewPagamentoService(pagamentoService)

	// Initialise Gin
	router := gin.Default()

	// Register routes
	server.RegisterRoutes(
		router,
		healthHandler,
		clienteHandler,
		abbonamentoHandler,
		pagamentoHandler,
	)

	// Initialise HTTP server
	httpServer := &http.Server{
		Addr:    net.JoinHostPort(cfg.Server.GetServerHost(), cfg.Server.GetServerPortString()),
		Handler: router,
	}
	println(httpServer.Addr)
	return &App{
		cfg:    cfg,
		db:     db,
		server: httpServer,
	}, nil
}

func (a *App) Run() error {
	return a.server.ListenAndServe()
}

func (a *App) Close() error {
	if a.server != nil {
		_ = a.server.Close()
	}
	if a.db != nil {
		return a.db.Close()
	}

	return nil
}
