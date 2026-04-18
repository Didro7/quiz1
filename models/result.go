package models

type Result struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	UserID uint `json:"user_id"`
	QuizID uint `json:"quiz_id"`
	Score  int  `json:"score"`
}
