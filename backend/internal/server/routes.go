package server

import (
	"github.com/Theunknown43/FitZoneManager/internal/handler"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	clienteHandler *handler.ClienteHandler,
) {
	api := router.Group("/api/v1")

	clienti := api.Group("/clienti")
	clienti.GET("", clienteHandler.GetAll)
	clienti.GET("/:id", clienteHandler.GetByID)
	clienti.POST("", clienteHandler.Create)
	clienti.PUT("/:id", clienteHandler.Update)
	clienti.DELETE("/:id", clienteHandler.Delete)

	// api.GET("/health", h.Health)

	// api.GET("/users", h.GetUsers)
	// api.GET("/users/:id", h.GetUser)
	// api.POST("/users", h.CreateUser)
	// api.PUT("/users/:id", h.UpdateUser)
	// api.DELETE("/users/:id", h.DeleteUser)
}
