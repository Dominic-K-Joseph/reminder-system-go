package routes

import (
	"reminder-system/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	api := r.Group("/api")

	{
		api.POST("/rules", controllers.CreateReminderRule)
		api.GET("/rules", controllers.GetRules)
		api.PUT("/rules/:id", controllers.UpdateRule)
		api.DELETE("/rules/:id", controllers.DeleteRule)
		api.PUT("/rules/toggle/:id", controllers.ToggleRule)

		api.GET("/logs", controllers.GetAuditLogs)

		api.GET("/tasks", controllers.GetTasks)
	}
}