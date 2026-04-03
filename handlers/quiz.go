package handlers

import (
	"quiz/config"
	"quiz/models"

	"github.com/gin-gonic/gin"
)

func CreateQuiz(c *gin.Context) {
	var quiz models.Quiz
	c.ShouldBindJSON(&quiz)

	config.DB.Create(&quiz)
	c.JSON(200, quiz)
}

func GetQuizzes(c *gin.Context) {
	var quizzes []models.Quiz
	config.DB.Find(&quizzes)

	c.JSON(200, quizzes)
}

func GetQuizByID(c *gin.Context) {
	id := c.Param("id")

	var quiz models.Quiz
	config.DB.First(&quiz, id)

	c.JSON(200, quiz)
}

func DeleteQuiz(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Quiz{}, id)

	c.JSON(200, gin.H{"message": "deleted"})
}
