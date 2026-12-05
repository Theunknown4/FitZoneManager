package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	dtos "github.com/Theunknown43/FitZoneManager/internal/handler/DTOs"
	"github.com/Theunknown43/FitZoneManager/internal/service"
	"github.com/gin-gonic/gin"
)

type PagamentoHandler struct {
	service *service.PagamentoService
}

func NewPagamentoService(s *service.PagamentoService) *PagamentoHandler {
	return &PagamentoHandler{
		service: s,
	}
}
func (h *PagamentoHandler) GetAll(c *gin.Context) {
	pagamenti, err := h.service.GetAll(c.Request.Context())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to retrieve payments"})
		fmt.Println(err)
		return
	}
	c.JSON(http.StatusOK, pagamenti)
}

func (h *PagamentoHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment ID"})
		return
	}
	pagamento, err := h.service.GetByID(
		c.Request.Context(),
		id,
	)

	if errors.Is(err, service.ErrPagamentoNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to retrieve payment"})
		return
	}

	c.JSON(http.StatusOK, pagamento)
}

func (h *PagamentoHandler) Create(c *gin.Context) {
	var request dtos.PagamentoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pagamento, err := request.ToModel()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Create(c.Request.Context(), &pagamento); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to create payment"})
		return
	}
	c.JSON(http.StatusCreated, pagamento)
}

func (h *PagamentoHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment id"})
		return
	}

	var request dtos.PagamentoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pagamento, err := request.ToModel()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pagamento.IDPagamento = id
	if err := h.service.Update(c.Request.Context(), &pagamento); err != nil {
		switch {
		case errors.Is(err, service.ErrPagamentoNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Pagamento not found"})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to update payment"})
		}
		return
	}
	c.JSON(http.StatusOK, pagamento)
}

func (h *PagamentoHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payment ID"})
		return
	}

	err = h.service.Delete(c.Request.Context(), id)

	if errors.Is(err, service.ErrPagamentoNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to delete payment"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *PagamentoHandler) GetByClienteID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid cliente ID"})
		return
	}

	pagamento, err := h.service.GetAllByClienteID(c.Request.Context(), id)
	if errors.Is(err, service.ErrPagamentoNotFound) {
		fmt.Printf("[ERROR] (pagamento_handler.GetByClienteID) %v\n", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}
	if err != nil {
		fmt.Printf("[ERROR] (pagamento_handler.GetByClienteID) %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to retrieve payment"})
		return
	}

	c.JSON(http.StatusOK, pagamento)
}
