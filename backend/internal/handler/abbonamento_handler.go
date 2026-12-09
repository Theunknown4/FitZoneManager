package handler

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	dtos "github.com/theunknown43/fitzonemanager/internal/handler/DTOs"
	"github.com/theunknown43/fitzonemanager/internal/model/abbonamento"
	"github.com/theunknown43/fitzonemanager/internal/service"
)

type AbbonamentoHandler struct {
	service *service.AbbonamentoService
}

var expiringInRegex = regexp.MustCompile(`^([1-9][0-9]*)([hdwmy])$`)

func NewAbbonamentoService(s *service.AbbonamentoService) *AbbonamentoHandler {
	return &AbbonamentoHandler{
		service: s,
	}
}

func parseOptionalBoolFlag(c *gin.Context, name string) (*bool, bool, error) {
	raw, exists := c.GetQuery(name)

	if !exists {
		return nil, false, nil
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return nil, true, err
	}
	return &parsed, true, nil
}

func parseExpiringIn(val string, now time.Time) (time.Time, error) {
	matches := expiringInRegex.FindStringSubmatch(val)
	if len(matches) != 3 {
		return time.Time{}, errors.New("invalid expiringIn format")
	}
	amount, err := strconv.Atoi(matches[1])
	if err != nil || amount <= 0 {
		return time.Time{}, errors.New("invalid expiringIn amount")
	}

	switch matches[2] {
	case "h":
		return now.Add(time.Duration(amount) * time.Hour), nil
	case "d":
		return now.AddDate(0, 0, amount), nil
	case "w":
		return now.AddDate(0, 0, amount*7), nil
	case "m":
		return now.AddDate(0, amount, 0), nil
	case "y":
		return now.AddDate(amount, 0, 0), nil
	default:
		return time.Time{}, errors.New("invalid expiringIn unit")
	}
}

func (h *AbbonamentoHandler) GetAll(c *gin.Context) {
	var filter abbonamento.AbbonamentoFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	validPtr, hasValid, err := parseOptionalBoolFlag(c, "validOnly")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid valid flag value"})
		return
	}

	expiredPtr, hasExpired, err := parseOptionalBoolFlag(c, "expiredOnly")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid expired flag value"})
		return
	}

	if hasValid && hasExpired {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You cannot use both flags at once"})
	}

	filter.ValidOnly = strings.ToLower(strings.TrimSpace(filter.ValidOnly))
	filter.ExpiredOnly = strings.ToLower(strings.TrimSpace(filter.ExpiredOnly))
	filter.ExpiringIn = strings.ToLower(strings.TrimSpace(filter.ExpiringIn))

	if _, hasExpiringIn := c.GetQuery("expiringIn"); hasExpiringIn {
		if expiredPtr != nil && *expiredPtr {
			c.JSON(http.StatusBadRequest, gin.H{"error": "You cannot use expiringIn with expiredOnly"})
			return
		}
		if filter.ExpiringIn == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid expiringIn query param. Examples: 24h, 7d, 2w, 1m, 1y"})
			return
		}
		cutoff, err := parseExpiringIn(filter.ExpiringIn, time.Now().UTC())
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid expiringIn query param. Examples: 20h, 5d, 1w, 5m, 4y"})
			println(err.Error())
			return
		}
		filter.ExpiresBefore = &cutoff
	}

	if validPtr != nil {
		filter.ValidOnly = strconv.FormatBool(*validPtr)
	}
	if expiredPtr != nil {
		filter.ExpiredOnly = strconv.FormatBool(*expiredPtr)
	}

	abbonamenti, err := h.service.GetAll(c.Request.Context(), &filter)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to retrieve abbonamento"})
		return
	}
	c.JSON(http.StatusOK, abbonamenti)
}

func (h *AbbonamentoHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid abbonamento ID",
		})
		return
	}
	abbonamento, err := h.service.GetByID(
		c.Request.Context(),
		id,
	)

	if errors.Is(err, service.ErrAbbonamentoNotFound) {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Abbonamento not found",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to retrieve abbonamento",
		})
		return
	}

	c.JSON(http.StatusOK, abbonamento)
}

func (h *AbbonamentoHandler) Create(c *gin.Context) {
	var request dtos.AbbonamentoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	abbonamento, err := request.ToModel()

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Create(c.Request.Context(), &abbonamento); err != nil {
		if errors.Is(err, service.ErrInvalidReference) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Client does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to create abbonamento",
		})
		return
	}
	c.JSON(http.StatusCreated, abbonamento)
}

func (h *AbbonamentoHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid abbonamento id"})
		return
	}
	var request dtos.AbbonamentoRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	abbonamento, err := request.ToModel()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	abbonamento.IDAbbonamento = id
	if err := h.service.Update(c.Request.Context(), &abbonamento); err != nil {
		switch {
		case errors.Is(err, service.ErrAbbonamentoNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Abbonamento not found"})
		case errors.Is(err, service.ErrInvalidReference):
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "Client does not ecist"})

		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to update abbonamento"})
		}
		return
	}
	c.JSON(http.StatusOK, abbonamento)
}

func (h *AbbonamentoHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid abbonamento ID"})
		return
	}

	err = h.service.Delete(c.Request.Context(), id)

	if errors.Is(err, service.ErrAbbonamentoNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Abbonamento not found"})
		return
	}
	if errors.Is(err, service.ErrResourceInUse) {
		c.JSON(http.StatusConflict, gin.H{"error": "Subscription cannot be deleted while payments exist"})
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Unable to delete abbonamento"})
		return
	}

	c.Status(http.StatusNoContent)
}
