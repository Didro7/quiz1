package models

type Answer struct {
	ID         uint `gorm:"primaryKey"`
	QuestionID uint
	Text       string
	IsCorrect  bool
}
