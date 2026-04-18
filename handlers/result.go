package handlers

import (
	"github.com/gin-gonic/gin"
	"quiz/config"
	"quiz/models"
)

type SubmitRequest struct {
	UserID  uint          `json:"user_id"`
	QuizID  uint          `json:"quiz_id"`
	Answers map[uint]uint `json:"answers"`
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
	id := c.Param("userId")

	var results []models.Result
	config.DB.Where("user_id = ?", id).Find(&results)

	c.JSON(200, results)
}
