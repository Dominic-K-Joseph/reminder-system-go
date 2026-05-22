package models

import "time"

type AuditLog struct {
	ID        uint      `gorm:"primaryKey"`
	Event     string    `json:"event"`
	Details   string    `json:"details"`
	CreatedAt time.Time
}