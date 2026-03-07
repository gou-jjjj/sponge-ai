package flashcard

import (
	"net/http"
	"sponge-ai/backend/internal/middleware"
	"sponge-ai/backend/internal/service"
	"sponge-ai/backend/pkg/algorithm/sm2"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler Flashcard处理器
type Handler struct {
	flashcardService *service.FlashcardService
	studySetService  *service.StudySetService
}

// NewHandler 创建Flashcard处理器
func NewHandler(db *gorm.DB) *Handler {
	return &Handler{
		flashcardService: service.NewFlashcardService(db),
		studySetService:  service.NewStudySetService(db),
	}
}

// CreateFlashcard 创建闪卡
func (h *Handler) CreateFlashcard(c *gin.Context) {
	userID := middleware.GetUserID(c)
	studySetID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		Front string `json:"front" binding:"required"`
		Back  string `json:"back" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	flashcard, err := h.flashcardService.CreateFlashcard(uint(studySetID), req.Front, req.Back, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, flashcard)
}

// ListFlashcards 获取闪卡列表
func (h *Handler) ListFlashcards(c *gin.Context) {
	userID := middleware.GetUserID(c)
	studySetID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	flashcards, err := h.flashcardService.ListFlashcards(uint(studySetID), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, flashcards)
}

// UpdateFlashcard 更新闪卡
func (h *Handler) UpdateFlashcard(c *gin.Context) {
	userID := middleware.GetUserID(c)
	flashcardID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		Front string `json:"front" binding:"required"`
		Back  string `json:"back" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.flashcardService.UpdateFlashcard(uint(flashcardID), req.Front, req.Back, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Flashcard updated successfully"})
}

// DeleteFlashcard 删除闪卡
func (h *Handler) DeleteFlashcard(c *gin.Context) {
	userID := middleware.GetUserID(c)
	flashcardID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	if err := h.flashcardService.DeleteFlashcard(uint(flashcardID), userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Flashcard deleted successfully"})
}

// ReviewFlashcard 复习闪卡
func (h *Handler) ReviewFlashcard(c *gin.Context) {
	userID := middleware.GetUserID(c)
	flashcardID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	var req struct {
		Quality int `json:"quality" binding:"required,min=0,max=5"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	review, err := h.flashcardService.ReviewFlashcard(uint(flashcardID), userID, sm2.Quality(req.Quality))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, review)
}

// GetDueFlashcards 获取待复习的闪卡
func (h *Handler) GetDueFlashcards(c *gin.Context) {
	userID := middleware.GetUserID(c)
	limit := 20 // 默认20张

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	flashcards, err := h.flashcardService.GetDueFlashcards(userID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, flashcards)
}

// GetLearningProgress 获取学习进度
func (h *Handler) GetLearningProgress(c *gin.Context) {
	userID := middleware.GetUserID(c)
	studySetID, _ := strconv.ParseUint(c.Param("id"), 10, 32)

	progress, err := h.flashcardService.GetLearningProgress(uint(studySetID), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, progress)
}
