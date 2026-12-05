package server

import (
	"github.com/Theunknown43/FitZoneManager/internal/handler"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	healthHandler *handler.HealthHandler,
	clienteHandler *handler.ClienteHandler,
	abbonamentoHandler *handler.AbbonamentoHandler,
	pagamentoHandler *handler.PagamentoHandler,
) {
	api := router.Group("/api/v1")

	// ------------- HEALTH -----------
	EP_health := api.Group("/health")
	EP_health.GET("", healthHandler.Live)
	EP_health.GET("/ready", healthHandler.Ready)

	// ------------ CLIENTI ------------
	EP_clienti := api.Group("/clienti")
	EP_clienti.GET("", clienteHandler.GetAll)
	EP_clienti.GET("/:id", clienteHandler.GetByID)
	EP_clienti.GET("/:id/pagamenti", pagamentoHandler.GetByClienteID)
	EP_clienti.POST("", clienteHandler.Create)
	EP_clienti.PUT("/:id", clienteHandler.Update)
	EP_clienti.DELETE("/:id", clienteHandler.Delete)

	// ----------- Abbonamenti ----------
	EP_abbonamenti := api.Group("/abbonamenti")
	EP_abbonamenti.GET("", abbonamentoHandler.GetAll)
	EP_abbonamenti.GET("/:id", abbonamentoHandler.GetByID)
	EP_abbonamenti.POST("", abbonamentoHandler.Create)
	EP_abbonamenti.PUT("/:id", abbonamentoHandler.Update)
	EP_abbonamenti.DELETE("/:id", abbonamentoHandler.Delete)

	// ----------- Pagamenti ----------------
	EP_pagamenti := api.Group("/pagamenti")
	EP_pagamenti.GET("", pagamentoHandler.GetAll)
	EP_pagamenti.GET("/:id", pagamentoHandler.GetByID)
	EP_pagamenti.POST("", pagamentoHandler.Create)
	EP_pagamenti.PUT("/:id", pagamentoHandler.Update)
	EP_pagamenti.DELETE("/:id", pagamentoHandler.Delete)
}
