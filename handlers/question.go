package handlers

import (
	"quiz/config"
	"quiz/models"

	"github.com/gin-gonic/gin"
)

func CreateQuestion(c *gin.Context) {
	var q models.Question
	c.ShouldBindJSON(&q)

	config.DB.Create(&q)
	c.JSON(200, q)
}

func CreateAnswer(c *gin.Context) {
	var a models.Answer
	c.ShouldBindJSON(&a)

	config.DB.Create(&a)
	c.JSON(200, a)
}
