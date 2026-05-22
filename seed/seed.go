package seed

import (
	"reminder-system/config"
	"reminder-system/models"
	"time"
)

func SeedTasks() {

	var count int64

	config.DB.Model(&models.Task{}).Count(&count)

	if count > 0 {
		return
	}

	tasks := []models.Task{
		{
			Title:       "Pay Electricity Bill",
			Description: "Need to pay before due date",
			DueDate:     time.Now().Add(2 * time.Minute),
			Status:      "pending",
		},
		{
			Title:       "Doctor Appointment",
			Description: "Visit hospital",
			DueDate:     time.Now().Add(3 * time.Minute),
			Status:      "pending",
		},
		{
			Title:       "Submit Assignment",
			Description: "College work",
			DueDate:     time.Now().Add(4 * time.Minute),
			Status:      "pending",
		},
		{
			Title:       "Client Meeting",
			Description: "Zoom call",
			DueDate:     time.Now().Add(5 * time.Minute),
			Status:      "pending",
		},
		{
			Title:       "Buy Groceries",
			Description: "Milk and bread",
			DueDate:     time.Now().Add(6 * time.Minute),
			Status:      "pending",
		},
	}

	for _, task := range tasks {
		config.DB.Create(&task)
	}
}