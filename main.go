package main

import (
	"github.com/gin-gonic/gin"
	"quiz/config"
	"quiz/models"
	"quiz/routes"
)

func main() {
	r := gin.Default()

	config.ConnectDB()

	config.DB.AutoMigrate(
		&models.User{},
		&models.Quiz{},
		&models.Question{},
		&models.Answer{},
		&models.Result{},
	)

	routes.SetupRoutes(r)

	r.Run(":8080")
}
