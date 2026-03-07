package service

import (
	"errors"
	"sponge-ai/backend/internal/model"

	"gorm.io/gorm"
)

// StudySetService 学习集服务
type StudySetService struct {
	db *gorm.DB
}

// NewStudySetService 创建学习集服务
func NewStudySetService(db *gorm.DB) *StudySetService {
	return &StudySetService{db: db}
}

// CreateStudySet 创建学习集
func (s *StudySetService) CreateStudySet(userID uint, title, description string, isPublic bool) (*model.StudySet, error) {
	studySet := &model.StudySet{
		UserID:      userID,
		Title:       title,
		Description: description,
		IsPublic:    isPublic,
	}

	if err := s.db.Create(studySet).Error; err != nil {
		return nil, err
	}

	return studySet, nil
}

// GetStudySet 获取学习集
func (s *StudySetService) GetStudySet(id uint, userID uint) (*model.StudySet, error) {
	var studySet model.StudySet
	err := s.db.Where("id = ? AND (user_id = ? OR is_public = ?)", id, userID, true).
		Preload("Flashcards").
		First(&studySet).Error

	if err != nil {
		return nil, err
	}

	return &studySet, nil
}

// ListStudySets 获取用户的学习集列表
func (s *StudySetService) ListStudySets(userID uint) ([]model.StudySet, error) {
	var studySets []model.StudySet
	err := s.db.Where("user_id = ?", userID).
		Order("updated_at DESC").
		Find(&studySets).Error

	if err != nil {
		return nil, err
	}

	return studySets, nil
}

// UpdateStudySet 更新学习集
func (s *StudySetService) UpdateStudySet(id uint, userID uint, title, description string, isPublic bool) error {
	result := s.db.Model(&model.StudySet{}).
		Where("id = ? AND user_id = ?", id, userID).
		Updates(map[string]interface{}{
			"title":       title,
			"description": description,
			"is_public":   isPublic,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("study set not found")
	}

	return nil
}

// DeleteStudySet 删除学习集
func (s *StudySetService) DeleteStudySet(id uint, userID uint) error {
	result := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.StudySet{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("study set not found")
	}

	return nil
}
