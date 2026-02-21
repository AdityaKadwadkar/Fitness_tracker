package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/kadwa/fitness-tracker-api/controllers"
	"github.com/kadwa/fitness-tracker-api/middleware"
)

func SetupRoutes(r *gin.Engine) {
	// Public routes
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.JWTAuthMiddleware())
	{
		// Workout routes
		protected.POST("/workouts", controllers.CreateWorkout)
		protected.GET("/workouts", controllers.GetWorkouts)
		protected.GET("/workouts/:id", controllers.GetWorkoutByID)
		protected.DELETE("/workouts/:id", controllers.DeleteWorkout)

		// Progress routes
		protected.GET("/progress", controllers.GetProgress)

		// Leaderboard routes
		protected.GET("/leaderboard", controllers.GetLeaderboard)
	}
}
