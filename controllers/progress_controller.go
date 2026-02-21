package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/kadwa/fitness-tracker-api/config"
	"github.com/kadwa/fitness-tracker-api/models"
)

type ProgressSummary struct {
	TotalWorkouts   int64   `json:"total_workouts"`
	TotalCalories   int64   `json:"total_calories"`
	TotalDuration   int64   `json:"total_duration_minutes"`
	AverageDuration float64 `json:"average_duration_minutes"`
	CurrentStreak   int     `json:"current_streak"`
	LongestStreak   int     `json:"longest_streak"`
}

func GetProgress(c *gin.Context) {
	userID := c.MustGet("user_id").(uuid.UUID)

	var stats ProgressSummary

	// Aggregate workout stats
	config.DB.Model(&models.Workout{}).Where("user_id = ?", userID).Count(&stats.TotalWorkouts)
	config.DB.Model(&models.Workout{}).Where("user_id = ?", userID).Select("SUM(calories)").Scan(&stats.TotalCalories)
	config.DB.Model(&models.Workout{}).Where("user_id = ?", userID).Select("SUM(duration_minutes)").Scan(&stats.TotalDuration)

	if stats.TotalWorkouts > 0 {
		stats.AverageDuration = float64(stats.TotalDuration) / float64(stats.TotalWorkouts)
	}

	// Get streak info
	var streak models.Streak
	config.DB.Where("user_id = ?", userID).First(&streak)
	stats.CurrentStreak = streak.CurrentStreak
	stats.LongestStreak = streak.LongestStreak

	// Get chart data (last 7 days)
	type ChartData struct {
		Date     string `json:"date"`
		Calories int    `json:"calories"`
	}
	var last7Days []ChartData
	
	// Query for last 7 days aggregation (compatible with SQLite and Postgres)
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	config.DB.Table("workouts").
		Select("strftime('%Y-%m-%d', date) as date, sum(calories) as calories").
		Where("user_id = ? AND date >= ?", userID, sevenDaysAgo).
		Group("date").
		Order("date ASC").
		Scan(&last7Days)

	c.JSON(http.StatusOK, gin.H{
		"summary": stats,
		"history": last7Days,
	})
}
