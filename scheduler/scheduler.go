package scheduler

import (
	"fmt"
	"reminder-system/config"
	"reminder-system/models"
	"time"

	"github.com/robfig/cron/v3"
)

func StartScheduler() {

	c := cron.New()

	c.AddFunc("@every 10s", func() {

		fmt.Println("Running Reminder Scheduler...")

		var rules []models.ReminderRule

		config.DB.Where("is_active = ?", true).Find(&rules)

		var tasks []models.Task

		config.DB.Find(&tasks)

		now := time.Now()

		for _, rule := range rules {

			for _, task := range tasks {

				diff := task.DueDate.Sub(now)

				minutes := int(diff.Minutes())

				if minutes == rule.MinutesBefore {

					fmt.Printf("Reminder: %s\n", task.Title)

					log := models.AuditLog{
						Event: "REMINDER_TRIGGERED",
						Details: fmt.Sprintf(
							"Task: %s | Rule: %s",
							task.Title,
							rule.Name,
						),
					}

					config.DB.Create(&log)
				}
			}
		}
	})

	c.Start()
}