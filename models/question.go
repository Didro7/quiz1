package models

type Question struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	QuizID uint   `json:"quiz_id"`
	Text   string `json:"text"`
}
