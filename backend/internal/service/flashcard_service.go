package service

import (
	"errors"
	"sponge-ai/backend/internal/model"
	"sponge-ai/backend/pkg/algorithm/sm2"
	"time"

	"gorm.io/gorm"
)

// FlashcardService Flashcard服务
type FlashcardService struct {
	db *gorm.DB
}

// NewFlashcardService 创建Flashcard服务
func NewFlashcardService(db *gorm.DB) *FlashcardService {
	return &FlashcardService{db: db}
}

// CreateFlashcard 创建闪卡
func (s *FlashcardService) CreateFlashcard(studySetID uint, front, back string, userID uint) (*model.Flashcard, error) {
	// 验证学习集是否存在且属于用户
	var studySet model.StudySet
	if err := s.db.Where("id = ? AND user_id = ?", studySetID, userID).First(&studySet).Error; err != nil {
		return nil, errors.New("study set not found")
	}

	// 获取当前最大position
	var maxPosition int
	s.db.Model(&model.Flashcard{}).Where("study_set_id = ?", studySetID).Select("COALESCE(MAX(position), -1)").Scan(&maxPosition)

	flashcard := &model.Flashcard{
		StudySetID: studySetID,
		Front:      front,
		Back:       back,
		Position:   maxPosition + 1,
	}

	if err := s.db.Create(flashcard).Error; err != nil {
		return nil, err
	}

	return flashcard, nil
}

// GetFlashcard 获取闪卡
func (s *FlashcardService) GetFlashcard(id uint, userID uint) (*model.Flashcard, error) {
	var flashcard model.Flashcard
	err := s.db.Joins("JOIN study_sets ON flashcards.study_set_id = study_sets.id").
		Where("flashcards.id = ? AND study_sets.user_id = ?", id, userID).
		First(&flashcard).Error

	if err != nil {
		return nil, err
	}

	return &flashcard, nil
}

// UpdateFlashcard 更新闪卡
func (s *FlashcardService) UpdateFlashcard(id uint, front, back string, userID uint) error {
	result := s.db.Model(&model.Flashcard{}).
		Joins("JOIN study_sets ON flashcards.study_set_id = study_sets.id").
		Where("flashcards.id = ? AND study_sets.user_id = ?", id, userID).
		Updates(map[string]interface{}{
			"front": front,
			"back":  back,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("flashcard not found")
	}

	return nil
}

// DeleteFlashcard 删除闪卡
func (s *FlashcardService) DeleteFlashcard(id uint, userID uint) error {
	result := s.db.Where("id IN (SELECT flashcards.id FROM flashcards JOIN study_sets ON flashcards.study_set_id = study_sets.id WHERE flashcards.id = ? AND study_sets.user_id = ?)", id, userID).
		Delete(&model.Flashcard{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("flashcard not found")
	}

	return nil
}

// ListFlashcards 获取学习集的所有闪卡
func (s *FlashcardService) ListFlashcards(studySetID uint, userID uint) ([]model.Flashcard, error) {
	// 验证学习集是否存在且属于用户
	var studySet model.StudySet
	if err := s.db.Where("id = ? AND user_id = ?", studySetID, userID).First(&studySet).Error; err != nil {
		return nil, errors.New("study set not found")
	}

	var flashcards []model.Flashcard
	err := s.db.Where("study_set_id = ?", studySetID).Order("position").Find(&flashcards).Error
	if err != nil {
		return nil, err
	}

	return flashcards, nil
}

// ReviewFlashcard 复习闪卡
func (s *FlashcardService) ReviewFlashcard(flashcardID uint, userID uint, quality sm2.Quality) (*model.CardReview, error) {
	// 获取或创建复习记录
	var review model.CardReview
	err := s.db.Where("user_id = ? AND flashcard_id = ?", userID, flashcardID).First(&review).Error

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 如果是新卡片，初始化
	if errors.Is(err, gorm.ErrRecordNotFound) {
		review = model.CardReview{
			UserID:      userID,
			FlashcardID: flashcardID,
			Status:      "learning",
			EaseFactor:  2.5,
			IntervalDays: 0,
			Repetitions: 0,
		}
	}

	// 使用SM-2算法计算下次复习
	result := sm2.Calculate(review.EaseFactor, review.IntervalDays, review.Repetitions, quality)

	// 更新复习记录
	now := time.Now()
	review.EaseFactor = result.EaseFactor
	review.IntervalDays = result.IntervalDays
	review.Repetitions = result.Repetitions
	review.NextReviewAt = &result.NextReview
	review.LastReviewedAt = &now
	review.Status = sm2.GetCardStatus(result.Repetitions, result.IntervalDays)

	if review.ID == 0 {
		err = s.db.Create(&review).Error
	} else {
		err = s.db.Save(&review).Error
	}

	if err != nil {
		return nil, err
	}

	return &review, nil
}

// GetDueFlashcards 获取待复习的闪卡
func (s *FlashcardService) GetDueFlashcards(userID uint, limit int) ([]model.Flashcard, error) {
	var flashcards []model.Flashcard

	now := time.Now()

	// 查询需要复习的卡片
	err := s.db.Joins("LEFT JOIN card_reviews ON flashcards.id = card_reviews.flashcard_id AND card_reviews.user_id = ?", userID).
		Joins("JOIN study_sets ON flashcards.study_set_id = study_sets.id").
		Where("study_sets.user_id = ?", userID).
		Where("card_reviews.id IS NULL OR card_reviews.next_review_at IS NULL OR card_reviews.next_review_at <= ?", now).
		Limit(limit).
		Find(&flashcards).Error

	if err != nil {
		return nil, err
	}

	return flashcards, nil
}

// GetLearningProgress 获取学习进度
func (s *FlashcardService) GetLearningProgress(studySetID uint, userID uint) (*model.LearningProgress, error) {
	var progress model.LearningProgress
	err := s.db.Where("user_id = ? AND study_set_id = ?", userID, studySetID).First(&progress).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 创建新的进度记录
		progress = model.LearningProgress{
			UserID:     userID,
			StudySetID: studySetID,
			Level:      1,
		}

		// 计算卡片统计
		s.updateProgressStats(&progress)

		if err := s.db.Create(&progress).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}

	return &progress, nil
}

// updateProgressStats 更新进度统计
func (s *FlashcardService) updateProgressStats(progress *model.LearningProgress) {
	// 总卡片数
	var totalCards int64
	s.db.Model(&model.Flashcard{}).Where("study_set_id = ?", progress.StudySetID).Count(&totalCards)
	progress.TotalCards = int(totalCards)

	// 各状态卡片数
	var learningCards int64
	s.db.Model(&model.CardReview{}).
		Where("user_id = ? AND flashcard_id IN (SELECT id FROM flashcards WHERE study_set_id = ?)", progress.UserID, progress.StudySetID).
		Where("status = ?", "learning").
		Count(&learningCards)
	progress.LearningCards = int(learningCards)

	var reviewingCards int64
	s.db.Model(&model.CardReview{}).
		Where("user_id = ? AND flashcard_id IN (SELECT id FROM flashcards WHERE study_set_id = ?)", progress.UserID, progress.StudySetID).
		Where("status = ?", "reviewing").
		Count(&reviewingCards)
	progress.ReviewingCards = int(reviewingCards)

	var knownCards int64
	s.db.Model(&model.CardReview{}).
		Where("user_id = ? AND flashcard_id IN (SELECT id FROM flashcards WHERE study_set_id = ?)", progress.UserID, progress.StudySetID).
		Where("status = ?", "known").
		Count(&knownCards)
	progress.KnownCards = int(knownCards)

	var masteredCards int64
	s.db.Model(&model.CardReview{}).
		Where("user_id = ? AND flashcard_id IN (SELECT id FROM flashcards WHERE study_set_id = ?)", progress.UserID, progress.StudySetID).
		Where("status = ?", "mastered").
		Count(&masteredCards)
	progress.MasteredCards = int(masteredCards)

	// 计算进度百分比
	if progress.TotalCards > 0 {
		masteredAndKnown := progress.MasteredCards + progress.KnownCards
		progress.ProgressPercentage = float64(masteredAndKnown) / float64(progress.TotalCards) * 100
	}
}
