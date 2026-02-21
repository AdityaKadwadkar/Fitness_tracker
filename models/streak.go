package models

import (
	"time"

	"github.com/google/uuid"
)

type Streak struct {
	UserID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_id"`
	CurrentStreak    int       `json:"current_streak"`
	LongestStreak    int       `json:"longest_streak"`
	LastWorkoutDate  time.Time `json:"last_workout_date"`
	UpdatedAt        time.Time `json:"updated_at"`
}
