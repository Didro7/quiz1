package handlers

import (
	"github.com/gin-gonic/gin"
	"quiz/config"
	"quiz/models"
	"quiz/utils"
)

func Register(c *gin.Context) {
	var user models.User
	c.ShouldBindJSON(&user)

	config.DB.Create(&user)
	c.JSON(200, user)
}

func Login(c *gin.Context) {
	var input models.User
	var user models.User

	c.ShouldBindJSON(&input)

	config.DB.Where("username = ? AND password = ?", input.Username, input.Password).First(&user)

	if user.ID == 0 {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	token, _ := utils.GenerateToken(user.ID)

	c.JSON(200, gin.H{"token": token})
}
