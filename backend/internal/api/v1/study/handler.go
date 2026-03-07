package study

import (
	"net/http"
	"sponge-ai/backend/internal/middleware"
	"sponge-ai/backend/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler StudySet处理器
type Handler struct {
	studySetService *service.StudySetService
}

// NewHandler 创建StudySet处理器
func NewHandler(db *gorm.DB) *Handler {
	return &Handler{
		studySetService: service.NewStudySetService(db),
	}
}

// CreateStudySet 创建学习集
func (h *Handler) CreateStudySet(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		IsPublic    bool   `json:"is_public"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	studySet, err := h.studySetService.CreateStudySet(userID, req.Title, req.Description, req.IsPublic)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, studySet)
}

// GetStudySet 获取学习集
func (h *Handler) GetStudySet(c *gin.Context) {
	userID := middleware.GetUserID(c)
	studySetID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	studySet, err := h.studySetService.GetStudySet(uint(studySetID), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Study set not found"})
		return
	}

	c.JSON(http.StatusOK, studySet)
}

// ListStudySets 获取学习集列表
func (h *Handler) ListStudySets(c *gin.Context) {
	userID := middleware.GetUserID(c)

	studySets, err := h.studySetService.ListStudySets(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, studySets)
}

// UpdateStudySet 更新学习集
func (h *Handler) UpdateStudySet(c *gin.Context) {
	userID := middleware.GetUserID(c)
	studySetID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		IsPublic    bool   `json:"is_public"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.studySetService.UpdateStudySet(uint(studySetID), userID, req.Title, req.Description, req.IsPublic); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Study set updated successfully"})
}

// DeleteStudySet 删除学习集
func (h *Handler) DeleteStudySet(c *gin.Context) {
	userID := middleware.GetUserID(c)
	studySetID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	if err := h.studySetService.DeleteStudySet(uint(studySetID), userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Study set deleted successfully"})
}
