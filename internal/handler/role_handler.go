package handler

import (
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	service *service.BusinessService
}

func NewRoleHandler(service *service.BusinessService) *RoleHandler {
	return &RoleHandler{
		service: service,
	}
}

// CreateRole handles POST /api/v1/roles
func (h *RoleHandler) CreateRole(c *gin.Context) {
	var dto models.RoleDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid request body", err))
		return
	}

	role, err := h.service.CreateRole(c.Request.Context(), dto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Failed to create role", err))
		return
	}

	c.JSON(http.StatusCreated, models.NewSuccessResponse("Role created successfully", role))
}

// GetRole handles GET /api/v1/roles/:id
func (h *RoleHandler) GetRole(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid role ID", err))
		return
	}

	role, err := h.service.GetRole(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.NewErrorResponse("Role not found", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Role retrieved successfully", role))
}

// ListRoles handles GET /api/v1/roles
func (h *RoleHandler) ListRoles(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	roles, err := h.service.ListRoles(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Failed to list roles", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Roles retrieved successfully", roles))
}

// UpdateRole handles PUT /api/v1/roles/:id
func (h *RoleHandler) UpdateRole(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid role ID", err))
		return
	}

	var dto models.RoleDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid request body", err))
		return
	}

	role, err := h.service.UpdateRole(c.Request.Context(), uint(id), dto)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Failed to update role", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Role updated successfully", role))
}

// DeleteRole handles DELETE /api/v1/roles/:id
func (h *RoleHandler) DeleteRole(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid role ID", err))
		return
	}

	if err := h.service.DeleteRole(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Failed to delete role", err))
		return
	}

	c.JSON(http.StatusOK, models.NewSuccessResponse("Role deleted successfully", nil))
}
