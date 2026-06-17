package transport

import (
	"net/http"

	"credit-decision-api/internal/domain"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service domain.Service
}

func NewHandler(service domain.Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.Default()

	api := router.Group("/api/v1")
	{
		api.POST("/applications", h.processApplication)
	}

	return router
}

func (h *Handler) processApplication(c *gin.Context) {
	var app domain.LoanApplication

	if err := c.ShouldBindJSON(&app); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	if app.ID == "" {
		app.ID = "APP-12345"
	}

	decision, err := h.service.Analyze(&app)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, decision)
}