package routes

import (
	"quiz/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	r.POST("/quizzes", handlers.CreateQuiz)
	r.GET("/quizzes", handlers.GetQuizzes)
	r.GET("/quizzes/:id", handlers.GetQuizByID)
	r.DELETE("/quizzes/:id", handlers.DeleteQuiz)

	r.POST("/questions", handlers.CreateQuestion)
	r.POST("/answers", handlers.CreateAnswer)

	r.POST("/submit", handlers.SubmitQuiz)
	r.GET("/results/:userId", handlers.GetResults)
}
