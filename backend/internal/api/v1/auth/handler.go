package auth

import (
	"net/http"
	"sponge-ai/backend/internal/middleware"
	"sponge-ai/backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler 认证处理器
type Handler struct {
	authService *service.AuthService
}

// NewHandler 创建认证处理器
func NewHandler(db *gorm.DB, jwtSecret string) *Handler {
	return &Handler{
		authService: service.NewAuthService(db, jwtSecret),
	}
}

// Register 用户注册
func (h *Handler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.authService.Register(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// Login 用户登录
func (h *Handler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.authService.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetMe 获取当前用户信息
func (h *Handler) GetMe(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// Logout 用户登出
func (h *Handler) Logout(c *gin.Context) {
	// 对于JWT，登出主要在客户端处理（删除token）
	// 这里可以添加token黑名单逻辑
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
}
