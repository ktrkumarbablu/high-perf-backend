package handler

import (
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.BusinessService
}

func NewUserHandler(service *service.BusinessService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

// CreateUser handles POST /api/v1/users
func (h *UserHandler) CreateUser(c *gin.Context) {
	var dto models.UserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid request body", err))
		return
	}

	user, err := h.service.CreateUser(c.Request.Context(), dto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Failed to create user", err))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("User created successfully", user))
}

// GetUser handles GET /api/v1/users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid user ID", err))
		return
	}

	user, err := h.service.GetUser(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse("User not found", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User retrieved successfully", user))
}

// ListUsers handles GET /api/v1/users
func (h *UserHandler) ListUsers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	users, err := h.service.ListUsers(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Failed to list users", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Users retrieved successfully", users))
}

// UpdateUser handles PUT /api/v1/users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid user ID", err))
		return
	}

	var dto models.UserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid request body", err))
		return
	}

	user, err := h.service.UpdateUser(c.Request.Context(), uint(id), dto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Failed to update user", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User updated successfully", user))
}

// DeleteUser handles DELETE /api/v1/users/:id
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid user ID", err))
		return
	}

	if err := h.service.DeleteUser(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Failed to delete user", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("User deleted successfully", nil))
}
