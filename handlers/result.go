package handlers

import (
	"quiz/config"
	"quiz/models"

	"github.com/gin-gonic/gin"
)

type SubmitRequest struct {
	UserID  uint          `json:"user_id"`
	QuizID  uint          `json:"quiz_id"`
	Answers map[uint]uint `json:"answers"` // questionID: answerID
}

func SubmitQuiz(c *gin.Context) {
	var req SubmitRequest
	c.ShouldBindJSON(&req)

	score := 0

	for _, answerID := range req.Answers {
		var ans models.Answer
		config.DB.First(&ans, answerID)

		if ans.IsCorrect {
			score++
		}
	}

	result := models.Result{
		UserID: req.UserID,
		QuizID: req.QuizID,
		Score:  score,
	}

	config.DB.Create(&result)

	c.JSON(200, result)
}

func GetResults(c *gin.Context) {
	userID := c.Param("userId")

	var results []models.Result
	config.DB.Where("user_id = ?", userID).Find(&results)

	c.JSON(200, results)
}
