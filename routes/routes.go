package routes

import (
	"quiz/handlers"
	"quiz/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())

	auth.POST("/quizzes", handlers.CreateQuiz)
	auth.GET("/quizzes", handlers.GetQuizzes)
	auth.GET("/quizzes/:id", handlers.GetQuizByID)
	auth.DELETE("/quizzes/:id", handlers.DeleteQuiz)

	auth.POST("/questions", handlers.CreateQuestion)
	auth.POST("/answers", handlers.CreateAnswer)

	auth.POST("/submit", handlers.SubmitQuiz)
	auth.GET("/results/:userId", handlers.GetResults)

	auth.GET("/quote", handlers.GetQuoteHandler)
}
