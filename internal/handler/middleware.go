package handler

import (
	"high-perf-backend/internal/models"
	"high-perf-backend/internal/utils"
	"net/http"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// Middleware handles application middleware
type Middleware struct {
	jwtManager *utils.JWTManager
	limiters   map[string]*rate.Limiter
	mu         sync.Mutex
}

// NewMiddleware creates a new Middleware instance
func NewMiddleware(jwtManager *utils.JWTManager) *Middleware {
	return &Middleware{
		jwtManager: jwtManager,
		limiters:   make(map[string]*rate.Limiter),
	}
}

// AuthMiddleware validates JWT tokens
func (m *Middleware) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.Response{
				Success: false,
				Message: "Authorization header is required",
			})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, models.Response{
				Success: false,
				Message: "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		claims, err := m.jwtManager.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, models.Response{
				Success: false,
				Message: "Invalid or expired token",
				Error:   err.Error(),
			})
			c.Abort()
			return
		}

		// Set context variables
		c.Set("userID", claims.UserID)
		c.Set("roleID", claims.RoleID)
		c.Set("email", claims.Email)
		c.Next()
	}
}

// RBACMiddleware checks if the user has the required role
// roleID: 1=Admin, 2=User (example)
func (m *Middleware) RBACMiddleware(requiredRoleID uint) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID, exists := c.Get("roleID")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.Response{
				Success: false,
				Message: "User role not found in context",
			})
			c.Abort()
			return
		}

		userRole := roleID.(uint)
		// Simple check: userRole must match requiredRoleID.
		// For more complex logic (greater than, permissions), expand here.
		// Assuming Admin (1) can access everything? Or explicit check?
		// Let's say Admin (1) can access anything requiredRoleID >= 1 ???
		// For now, strict match or "Admin always allowed"?
		// Be safe: if requiredRole is Admin(1), only Admin.
		// If requiredRole is User(2), Admin and User?
		// Let's implement: If User is Admin (1), they pass. Else match.

		if userRole == 1 {
			c.Next()
			return
		}

		if userRole != requiredRoleID {
			c.JSON(http.StatusForbidden, models.Response{
				Success: false,
				Message: "Insufficient permissions",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// SecurityHeadersMiddleware adds security headers to responses
func (m *Middleware) SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Next()
	}
}

// RateLimitMiddleware limits requests based on IP (In-Memory Token Bucket)
// r: rate limit (requests per second), b: burst size
func (m *Middleware) RateLimitMiddleware(r rate.Limit, b int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := m.getLimiter(ip, r, b)
		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, models.Response{
				Success: false,
				Message: "Too many requests",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

func (m *Middleware) getLimiter(ip string, r rate.Limit, b int) *rate.Limiter {
	m.mu.Lock()
	defer m.mu.Unlock()

	limiter, exists := m.limiters[ip]
	if !exists {
		limiter = rate.NewLimiter(r, b)
		m.limiters[ip] = limiter

		// Cleanup old entries logic could go here to prevent memory leak
		// For now, simple map
	}

	return limiter
}
