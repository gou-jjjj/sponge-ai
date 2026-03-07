package sm2

import (
	"math"
	"time"
)

// Quality 复习质量评分 (0-5)
type Quality int

const (
	QualityBlackout Quality = 0 // 完全不记得
	QualityWrong    Quality = 1 // 错误
	QualityHard     Quality = 2 // 困难，勉强记起
	QualityGood     Quality = 3 // 正确，有些犹豫
	QualityEasy     Quality = 4 // 正确，轻松
	QualityPerfect  Quality = 5 // 完美记忆
)

// ReviewResult SM-2算法复习结果
type ReviewResult struct {
	EaseFactor   float64   // 难度因子 (1.3-2.5)
	IntervalDays int       // 下次复习间隔（天）
	Repetitions  int       // 重复次数
	NextReview   time.Time // 下次复习时间
}

// Calculate 计算SM-2算法
// easeFactor: 当前难度因子 (默认2.5)
// intervalDays: 当前间隔天数
// repetitions: 当前重复次数
// quality: 复习质量 (0-5)
func Calculate(easeFactor float64, intervalDays int, repetitions int, quality Quality) ReviewResult {
	// 初始化难度因子
	if easeFactor == 0 {
		easeFactor = 2.5
	}

	// 计算新的难度因子
	newEaseFactor := easeFactor + (0.1 - float64(5-quality)*(0.08+float64(5-quality)*0.02))

	// 限制难度因子范围 [1.3, 2.5]
	if newEaseFactor < 1.3 {
		newEaseFactor = 1.3
	}

	var newIntervalDays int
	var newRepetitions int

	// 如果质量低于3，重置学习进度
	if quality < 3 {
		newRepetitions = 0
		newIntervalDays = 1
	} else {
		newRepetitions = repetitions + 1

		// 根据重复次数计算间隔
		switch newRepetitions {
		case 1:
			newIntervalDays = 1
		case 2:
			newIntervalDays = 6
		default:
			// I(n) = I(n-1) * EF
			newIntervalDays = int(math.Round(float64(intervalDays) * newEaseFactor))
		}
	}

	// 计算下次复习时间
	nextReview := time.Now().Add(time.Duration(newIntervalDays) * 24 * time.Hour)

	return ReviewResult{
		EaseFactor:   newEaseFactor,
		IntervalDays: newIntervalDays,
		Repetitions:  newRepetitions,
		NextReview:   nextReview,
	}
}

// GetCardStatus 根据复习结果获取卡片状态
func GetCardStatus(repetitions int, intervalDays int) string {
	if repetitions == 0 {
		return "learning"
	} else if repetitions < 3 {
		return "reviewing"
	} else if intervalDays < 30 {
		return "known"
	} else {
		return "mastered"
	}
}
