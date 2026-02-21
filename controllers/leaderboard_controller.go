package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kadwa/fitness-tracker-api/config"
)

type LeaderboardEntry struct {
	Name          string `json:"name"`
	TotalWorkouts int64  `json:"total_workouts"`
	TotalCalories int64  `json:"total_calories"`
}

func GetLeaderboard(c *gin.Context) {
	sortBy := c.DefaultQuery("sort", "workouts") // workouts or calories

	var leaderboard []LeaderboardEntry

	query := config.DB.Table("users").
		Select("users.name, count(workouts.id) as total_workouts, sum(workouts.calories) as total_calories").
		Joins("left join workouts on workouts.user_id = users.id").
		Group("users.id, users.name")

	if sortBy == "calories" {
		query = query.Order("total_calories DESC")
	} else {
		query = query.Order("total_workouts DESC")
	}

	if err := query.Limit(10).Scan(&leaderboard).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch leaderboard"})
		return
	}

	c.JSON(http.StatusOK, leaderboard)
}
