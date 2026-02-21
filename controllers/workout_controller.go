package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kadwa/fitness-tracker-api/config"
	"github.com/kadwa/fitness-tracker-api/models"
	"github.com/kadwa/fitness-tracker-api/utils"
)

type WorkoutInput struct {
	Type            string    `json:"type" binding:"required"`
	DurationMinutes int       `json:"duration_minutes"`
	Calories        int       `json:"calories"`
	DistanceKM      float64   `json:"distance_km"`
	WeightKG        float64   `json:"weight_kg"`
	Reps            int       `json:"reps"`
	Date            time.Time `json:"date"`
}

func CreateWorkout(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var input WorkoutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Date.IsZero() {
		input.Date = time.Now()
	}

	workout := models.Workout{
		UserID:          userID,
		Type:            input.Type,
		DurationMinutes: input.DurationMinutes,
		Calories:        input.Calories,
		DistanceKM:      input.DistanceKM,
		WeightKG:        input.WeightKG,
		Reps:            input.Reps,
		Date:            input.Date,
	}

	if err := config.DB.Create(&workout).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workout"})
		return
	}

	// Update Streak
	var workouts []models.Workout
	config.DB.Where("user_id = ?", userID).Order("date desc").Limit(100).Find(&workouts)

	var streak models.Streak
	config.DB.Where("user_id = ?", userID).First(&streak)

	updatedStreak := utils.CalculateStreak(workouts, streak)
	config.DB.Save(&updatedStreak)

	c.JSON(http.StatusCreated, workout)
}

func GetWorkouts(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var workouts []models.Workout
	config.DB.Where("user_id = ?", userID).Order("date desc").Find(&workouts)

	c.JSON(http.StatusOK, workouts)
}

func GetWorkoutByID(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	id := c.Param("id")

	var workout models.Workout
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&workout).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Workout not found"})
		return
	}

	c.JSON(http.StatusOK, workout)
}

func DeleteWorkout(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)
	id := c.Param("id")

	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Workout{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workout"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Workout deleted successfully"})
}
