package main

import (
	"github.com/gin-gonic/gin"
	"math/rand"
	"time"
)

func main() {
	r := gin.Default()

	r.GET("/quote", func(c *gin.Context) {
		quotes := []string{
			"Keep learning!",
			"Practice makes perfect!",
			"Go is powerful!",
			"Never give up!",
			"Code every day!",
		}

		rand.Seed(time.Now().UnixNano())
		random := quotes[rand.Intn(len(quotes))]

		c.JSON(200, gin.H{"message": random})
	})

	r.Run(":8082")
}
