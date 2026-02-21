package utils

import (
	"time"

	"github.com/kadwa/fitness-tracker-api/models"
)

// CalculateStreak calculates the current and longest workout streak for a user.
// It expects a list of workout dates sorted in descending order.
func CalculateStreak(workouts []models.Workout, currentStreak models.Streak) models.Streak {
	if len(workouts) == 0 {
		return currentStreak
	}

	// Normalize today and yesterday for comparison
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)

	// Get the last workout date (latest)
	lastWorkoutDate := workouts[0].Date.UTC()
	lastWorkoutDay := time.Date(lastWorkoutDate.Year(), lastWorkoutDate.Month(), lastWorkoutDate.Day(), 0, 0, 0, 0, time.UTC)

	// If the last workout was before yesterday, the current streak is broken (reset to 1 if there's a workout today)
	if lastWorkoutDay.Before(yesterday) {
		currentStreak.CurrentStreak = 1
	} else {
		// Calculate streak from the sorted workout list
		streakCount := 0
		var prevDay time.Time

		for i, workout := range workouts {
			workoutDay := time.Date(workout.Date.Year(), workout.Date.Month(), workout.Date.Day(), 0, 0, 0, 0, time.UTC)
			
			if i == 0 {
				streakCount = 1
				prevDay = workoutDay
				continue
			}

			// If this workout is on the same day as previous, skip
			if workoutDay.Equal(prevDay) {
				continue
			}

			// If this workout is exactly one day before the previous day, continue streak
			if workoutDay.Equal(prevDay.AddDate(0, 0, -1)) {
				streakCount++
				prevDay = workoutDay
			} else {
				// Streak broken
				break
			}
		}
		currentStreak.CurrentStreak = streakCount
	}

	// Update longest streak if necessary
	if currentStreak.CurrentStreak > currentStreak.LongestStreak {
		currentStreak.LongestStreak = currentStreak.CurrentStreak
	}
	currentStreak.LastWorkoutDate = workouts[0].Date

	return currentStreak
}
