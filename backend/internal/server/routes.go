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
	EP_clienti.POST("", clienteHandler.Create)
	EP_clienti.PUT("/:id", clienteHandler.Update)
	EP_clienti.DELETE("/:id", clienteHandler.Delete)

	// ----------- Abbonamenti ----------
	EP_abbonamenti := api.Group("/abbonamenti")
	EP_abbonamenti.GET("", abbonamentoHandler.GetAll)
}
