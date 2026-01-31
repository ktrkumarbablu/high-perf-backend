package handler

import (
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/repository"
	"high-perf-backend/internal/service"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// HTTPHandler handles HTTP requests
type HTTPHandler struct {
	service     *service.BusinessService
	errorLogger repository.ErrorLogger
}

// NewHTTPHandler creates a new HTTP handler
func NewHTTPHandler(service *service.BusinessService, errorLogger repository.ErrorLogger) *HTTPHandler {
	return &HTTPHandler{
		service:     service,
		errorLogger: errorLogger,
	}
}

// GetService returns the business service instance
func (h *HTTPHandler) GetService() *service.BusinessService {
	return h.service
}

// ProcessRequest handles POST /api/process
func (h *HTTPHandler) ProcessRequest(c *gin.Context) {
	var req models.RequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logHTTPError(c, "http_error", "Invalid request body", err, "", "")
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid request body", err))
		return
	}

	result, err := h.service.ProcessRequest(c.Request.Context(), req.UserID, req.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("unable to process your request", err))
		return
	}

	c.JSON(http.StatusAccepted, models.NewSuccessResponse("Request submitted successfully", result))
}

// GetRequestStatus handles GET /api/request/:id
func (h *HTTPHandler) GetRequestStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logHTTPError(c, "http_error", "Invalid request ID", err, "", "")
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid request ID", err))
		return
	}

	req, err := h.service.GetRequestStatus(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("unable to process your request", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Request retrieved successfully", req))
}

// GetMetrics handles GET /api/metrics
func (h *HTTPHandler) GetMetrics(c *gin.Context) {
	metrics := h.service.GetWorkerPoolMetrics()
	c.JSON(http.StatusOK, models.NewSuccessResponse("Metrics retrieved successfully", metrics))
}

// HealthCheck handles GET /health
func (h *HTTPHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "high-perf-backend",
	})
}

// logHTTPError logs HTTP errors to the error database
func (h *HTTPHandler) logHTTPError(c *gin.Context, errorType, message string, err error, userID, requestID string) {
	errorLog := &models.ErrorLog{
		ErrorType:  errorType,
		Message:    message,
		Endpoint:   c.Request.URL.Path,
		Method:     c.Request.Method,
		StatusCode: c.Writer.Status(),
		UserID:     userID,
		RequestID:  requestID,
	}

	if err != nil {
		errorLog.StackTrace = err.Error()
	}

	if logErr := h.errorLogger.LogError(c.Request.Context(), errorLog); logErr != nil {
		log.Printf("Failed to log HTTP error: %v", logErr)
	}
}
