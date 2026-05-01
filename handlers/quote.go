package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"quiz/services"
)

func GetQuoteHandler(c *gin.Context) {
	msg, err := services.GetQuote()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}

	c.JSON(200, gin.H{"quote": msg})
}
