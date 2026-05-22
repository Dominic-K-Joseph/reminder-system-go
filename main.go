package main

import (
	"reminder-system/config"
	"reminder-system/models"
	"reminder-system/routes"
	"reminder-system/scheduler"
	"reminder-system/seed"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDB()

	config.DB.AutoMigrate(
		&models.Task{},
		&models.ReminderRule{},
		&models.AuditLog{},
	)

	seed.SeedTasks()

	scheduler.StartScheduler()

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "API Running",
		})
	})

	routes.SetupRoutes(r)

	r.Run(":8080")
}