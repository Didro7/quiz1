package handlers

import (
	"quiz/config"
	"quiz/models"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	config.DB.Create(&user)
	c.JSON(200, user)
}

func Login(c *gin.Context) {
	var input models.User
	var user models.User

	c.ShouldBindJSON(&input)

	config.DB.Where("username = ? AND password = ?", input.Username, input.Password).First(&user)

	if user.ID == 0 {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	c.JSON(200, user)
}
