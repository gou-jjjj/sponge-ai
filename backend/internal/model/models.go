package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID               uint           `gorm:"primarykey" json:"id"`
	Username         string         `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Email            string         `gorm:"uniqueIndex;size:100;not null" json:"email"`
	PasswordHash     string         `gorm:"size:255;not null" json:"-"`
	Avatar           string         `gorm:"size:255" json:"avatar"`
	Role             string         `gorm:"size:20;default:'student'" json:"role"`
	SubscriptionType string         `gorm:"size:20;default:'free'" json:"subscription_type"`
	Level            int            `gorm:"default:1" json:"level"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

// StudySet 学习集
type StudySet struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	UserID      uint           `gorm:"not null;index" json:"user_id"`
	Title       string         `gorm:"size:255;not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	IsPublic    bool           `gorm:"default:false" json:"is_public"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	User       User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Flashcards []Flashcard `gorm:"foreignKey:StudySetID" json:"flashcards,omitempty"`
}

// Flashcard 闪卡
type Flashcard struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	StudySetID uint           `gorm:"not null;index" json:"study_set_id"`
	Front      string         `gorm:"type:text;not null" json:"front"`
	Back       string         `gorm:"type:text;not null" json:"back"`
	Position   int            `gorm:"default:0" json:"position"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`

	StudySet    StudySet      `gorm:"foreignKey:StudySetID" json:"study_set,omitempty"`
	CardReviews []CardReview  `gorm:"foreignKey:FlashcardID" json:"card_reviews,omitempty"`
}

// CardReview 卡片复习记录
type CardReview struct {
	ID             uint           `gorm:"primarykey" json:"id"`
	UserID         uint           `gorm:"not null;index" json:"user_id"`
	FlashcardID    uint           `gorm:"not null;index" json:"flashcard_id"`
	Status         string         `gorm:"size:20;default:'learning'" json:"status"`
	EaseFactor     float64        `gorm:"type:decimal(3,2);default:2.5" json:"ease_factor"`
	IntervalDays   int            `gorm:"default:0" json:"interval_days"`
	Repetitions    int            `gorm:"default:0" json:"repetitions"`
	NextReviewAt   *time.Time     `json:"next_review_at"`
	LastReviewedAt *time.Time     `json:"last_reviewed_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Flashcard Flashcard `gorm:"foreignKey:FlashcardID" json:"flashcard,omitempty"`
}

// Test 测试
type Test struct {
	ID              uint           `gorm:"primarykey" json:"id"`
	StudySetID      uint           `gorm:"not null;index" json:"study_set_id"`
	Title           string         `gorm:"size:255;not null" json:"title"`
	DurationMinutes int            `json:"duration_minutes"`
	CreatedBy       uint           `gorm:"not null" json:"created_by"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	StudySet      StudySet       `gorm:"foreignKey:StudySetID" json:"study_set,omitempty"`
	Creator       User           `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	Questions     []TestQuestion `gorm:"foreignKey:TestID" json:"questions,omitempty"`
	TestAttempts  []TestAttempt  `gorm:"foreignKey:TestID" json:"test_attempts,omitempty"`
}

// TestQuestion 测试题目
type TestQuestion struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	TestID       uint           `gorm:"not null;index" json:"test_id"`
	QuestionType string         `gorm:"size:30;not null" json:"question_type"`
	QuestionText string         `gorm:"type:text;not null" json:"question_text"`
	CorrectAnswer string        `gorm:"type:text;not null" json:"correct_answer"`
	Options      string         `gorm:"type:json" json:"options"` // JSON array for multiple choice
	Points       int            `gorm:"default:1" json:"points"`
	Position     int            `gorm:"default:0" json:"position"`
	CreatedAt    time.Time      `json:"created_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	Test Test `gorm:"foreignKey:TestID" json:"test,omitempty"`
}

// TestAttempt 测试记录
type TestAttempt struct {
	ID          uint           `gorm:"primarykey" json:"id"`
	TestID      uint           `gorm:"not null;index" json:"test_id"`
	UserID      uint           `gorm:"not null;index" json:"user_id"`
	Score       float64        `gorm:"type:decimal(5,2)" json:"score"`
	TotalPoints int            `json:"total_points"`
	StartedAt   *time.Time     `json:"started_at"`
	CompletedAt *time.Time     `json:"completed_at"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	Test User `gorm:"foreignKey:TestID" json:"test,omitempty"`
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// StudyGuide 学习指南
type StudyGuide struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	StudySetID    uint           `gorm:"not null;index" json:"study_set_id"`
	Title         string         `gorm:"size:255;not null" json:"title"`
	Content       string         `gorm:"type:text;not null" json:"content"`
	GeneratedByAI bool           `gorm:"default:true" json:"generated_by_ai"`
	CreatedBy     uint           `gorm:"not null" json:"created_by"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	StudySet StudySet `gorm:"foreignKey:StudySetID" json:"study_set,omitempty"`
	Creator  User     `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}

// LearningProgress 学习进度
type LearningProgress struct {
	ID                uint           `gorm:"primarykey" json:"id"`
	UserID            uint           `gorm:"not null;uniqueIndex:idx_user_set" json:"user_id"`
	StudySetID        uint           `gorm:"not null;uniqueIndex:idx_user_set" json:"study_set_id"`
	ProgressPercentage float64       `gorm:"type:decimal(5,2);default:0" json:"progress_percentage"`
	Level             int            `gorm:"default:1" json:"level"`
	TotalCards        int            `gorm:"default:0" json:"total_cards"`
	KnownCards        int            `gorm:"default:0" json:"known_cards"`
	LearningCards     int            `gorm:"default:0" json:"learning_cards"`
	MasteredCards     int            `gorm:"default:0" json:"mastered_cards"`
	ReviewingCards    int            `gorm:"default:0" json:"reviewing_cards"`
	LastStudiedAt     *time.Time     `json:"last_studied_at"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`

	User     User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	StudySet StudySet `gorm:"foreignKey:StudySetID" json:"study_set,omitempty"`
}

// AutoMigrate 自动迁移所有模型
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&StudySet{},
		&Flashcard{},
		&CardReview{},
		&Test{},
		&TestQuestion{},
		&TestAttempt{},
		&StudyGuide{},
		&LearningProgress{},
	)
}
