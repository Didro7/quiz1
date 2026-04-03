package models

type Result struct {
	ID     uint `gorm:"primaryKey"`
	UserID uint
	QuizID uint
	Score  int
}
