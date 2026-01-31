package handler

import (
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.BusinessService
}

func NewAuthHandler(service *service.BusinessService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

// SignIn handles user login
func (h *AuthHandler) SignIn(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.Response{
			Success: false,
			Message: "Invalid request payload",
			Error:   err.Error(),
		})
		return
	}

	ip := c.ClientIP()
	ua := c.Request.UserAgent()

	tokenResponse, err := h.service.SignIn(c.Request.Context(), req.Email, req.Password, ip, ua)
	if err != nil {
		// Differentiate errors if needed, but keeping it generic for security often best
		// For detailed error, checking err message
		status := http.StatusUnauthorized
		if err.Error() == "account is locked" {
			status = http.StatusForbidden
		}

		c.JSON(status, models.Response{
			Success: false,
			Message: "Authentication failed",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Success: true,
		Message: "Login successful",
		Data:    tokenResponse,
	})
}

// SignOut handles user logout
func (h *AuthHandler) SignOut(c *gin.Context) {
	// In a real app, we'd extract the token from header to find the exact session to kill
	// or use a revocation request body.
	// For now, we take UserID from context (set by auth middleware, which we haven't built yet).
	// Let's assume this endpoint is protected and middleware sets "userID".

	// Since we haven't implemented the middlware in this task sequence yet,
	// we will assume a "refresh_token" is sent in body to revoke.

	type SignOutReq struct {
		RefreshToken string `json:"refresh_token"`
	}

	var req SignOutReq
	// Bind is optional, if empty we might just rely on AccessToken identity
	c.ShouldBindJSON(&req)

	userID, exists := c.Get("userID")
	ip := c.ClientIP()
	ua := c.Request.UserAgent()

	if exists {
		// Logged in user revoking session
		uid := userID.(uint)
		h.service.SignOutWithID(c.Request.Context(), uid, ip, ua)
	} else if req.RefreshToken != "" {
		// Anonymous user revoking a refresh token
		h.service.SignOut(c.Request.Context(), req.RefreshToken, ip, ua)
	}

	// We always return success to avoid leaking info
	c.JSON(http.StatusOK, models.Response{
		Success: true,
		Message: "Logged out successfully",
	})
}

// RefreshToken handles token rotation
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	// Not implemented yet
	c.JSON(http.StatusNotImplemented, models.Response{
		Success: false,
		Message: "Refresh token flow not implemented yet",
	})
}

// GetAuditLogs retrieves audit logs (Admin only)
func (h *AuthHandler) GetAuditLogs(c *gin.Context) {
	// Pagination
	limit := 10
	offset := 0
	// TODO: Parse limit/offset from query params properly, skipping for brevity or use helper
	// Assuming query binding could be done

	logs, err := h.service.GetAuditLogs(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.Response{
			Success: false,
			Message: "Failed to retrieve audit logs",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.Response{
		Success: true,
		Message: "Audit logs retrieved successfully",
		Data:    logs,
	})
}
