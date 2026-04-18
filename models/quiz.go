package models

type Quiz struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Title string `json:"title"`
}
