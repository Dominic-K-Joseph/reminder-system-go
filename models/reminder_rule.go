package models

import "time"

type ReminderRule struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `json:"name"`
	MinutesBefore   int       `json:"minutes_before"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}