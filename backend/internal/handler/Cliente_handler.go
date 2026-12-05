package handler

import (
	"errors"
	"net/http"
	"strconv"

	dtos "github.com/Theunknown43/FitZoneManager/internal/handler/DTOs"
	"github.com/Theunknown43/FitZoneManager/internal/service"
	"github.com/gin-gonic/gin"
)

type ClienteHandler struct {
	service *service.ClienteService
}

func NewClienteService(s *service.ClienteService) *ClienteHandler {
	return &ClienteHandler{
		service: s,
	}
}

func (h *ClienteHandler) GetAll(c *gin.Context) {
	clienti, err := h.service.GetAll(c.Request.Context())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to retrieve clients"})
		return
	}
	c.JSON(http.StatusOK, clienti)
}

func (h *ClienteHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid client ID"})
		return
	}
	cliente, err := h.service.GetByID(
		c.Request.Context(),
		id,
	)

	if errors.Is(err, service.ErrClienteNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to retrieve client"})
		return
	}

	c.JSON(http.StatusOK, cliente)
}

func (h *ClienteHandler) Create(c *gin.Context) {
	var request dtos.ClienteRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cliente, err := request.ToModel()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Create(c.Request.Context(), &cliente); err != nil {
		if errors.Is(err, service.ErrClienteAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "a client with this email already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to create client"})
		return
	}
	c.JSON(http.StatusCreated, cliente)
}
func (h *ClienteHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid client id"})
		return
	}

	var request dtos.ClienteRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cliente, err := request.ToModel()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cliente.IDCliente = id
	if err := h.service.Update(c.Request.Context(), &cliente); err != nil {
		switch {
		case errors.Is(err, service.ErrClienteNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Cliente not found"})
		case errors.Is(err, service.ErrClienteAlreadyExists):
			c.JSON(http.StatusConflict, gin.H{"error": "a client with this email already exists"})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to update client"})
		}
		return
	}
	c.JSON(http.StatusOK, cliente)
}

func (h *ClienteHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid client ID"})
		return
	}

	err = h.service.Delete(c.Request.Context(), id)

	if errors.Is(err, service.ErrClienteNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Client not found"})
		return
	}
	if errors.Is(err, service.ErrResourceInUse) {
		c.JSON(http.StatusConflict, gin.H{"error": "Client cannot be deleted while related records exist"})
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to delete client"})
		return
	}

	c.Status(http.StatusNoContent)
}
