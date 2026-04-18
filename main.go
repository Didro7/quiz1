package main

import (
	"github.com/gin-gonic/gin"
	"quiz/config"
	"quiz/routes"
)

func main() {
	r := gin.Default()

	config.ConnectDB()
	routes.SetupRoutes(r)

	r.Run(":8080")
}
