package models

import (
	"time"

	"github.com/google/uuid"
)

type Achievement struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID      uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	Title       string    `gorm:"size:100;not null" json:"title"`
	Description string    `json:"description"`
	RecordValue float64   `json:"record_value"`
	RecordType  string    `json:"record_type"` // calories, distance, duration, etc.
	AchievedAt  time.Time `json:"achieved_at"`
}
