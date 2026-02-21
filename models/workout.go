package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Workout struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID          uuid.UUID `gorm:"type:uuid;index:idx_user_date;not null" json:"user_id"`
	Type            string    `gorm:"size:50;not null" json:"type"` // running, gym, cycling, etc.
	DurationMinutes int       `json:"duration_minutes"`
	Calories        int       `json:"calories"`
	DistanceKM      float64   `json:"distance_km"`
	WeightKG        float64   `json:"weight_kg"`
	Reps            int       `json:"reps"`
	Date            time.Time `gorm:"index:idx_user_date;not null" json:"date"`
	CreatedAt       time.Time `json:"created_at"`
}

func (w *Workout) BeforeCreate(tx *gorm.DB) (err error) {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return
}
