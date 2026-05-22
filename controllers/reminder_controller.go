package controllers

import (
	"reminder-system/config"
	"reminder-system/models"

	"github.com/gin-gonic/gin"
)

func CreateReminderRule(c *gin.Context) {

	var rule models.ReminderRule

	c.BindJSON(&rule)

	config.DB.Create(&rule)

	log := models.AuditLog{
		Event:   "CREATE_RULE",
		Details: rule.Name,
	}

	config.DB.Create(&log)

	c.JSON(201, gin.H{
		"message": "Rule created",
		"data":    rule,
	})
}

func GetRules(c *gin.Context) {

	var rules []models.ReminderRule

	config.DB.Find(&rules)

	c.JSON(200, rules)
}

func UpdateRule(c *gin.Context) {

	id := c.Param("id")

	var rule models.ReminderRule

	config.DB.First(&rule, id)

	c.BindJSON(&rule)

	config.DB.Save(&rule)

	log := models.AuditLog{
		Event:   "UPDATE_RULE",
		Details: rule.Name,
	}

	config.DB.Create(&log)

	c.JSON(200, rule)
}

func DeleteRule(c *gin.Context) {

	id := c.Param("id")

	var rule models.ReminderRule

	if err := config.DB.First(&rule, id).Error; err != nil {

		c.JSON(404, gin.H{
			"message": "Rule not found",
		})

		return
	}

	config.DB.Delete(&rule)

	log := models.AuditLog{
		Event:   "DELETE_RULE",
		Details: rule.Name,
	}

	config.DB.Create(&log)

	c.JSON(200, gin.H{
		"message": "Rule deleted successfully",
	})
}

func ToggleRule(c *gin.Context) {

	id := c.Param("id")

	var rule models.ReminderRule

	if err := config.DB.First(&rule, id).Error; err != nil {

		c.JSON(404, gin.H{
			"message": "Rule not found",
		})

		return
	}

	rule.IsActive = !rule.IsActive

	config.DB.Save(&rule)

	log := models.AuditLog{
		Event:   "STATUS_CHANGE",
		Details: rule.Name,
	}

	config.DB.Create(&log)

	c.JSON(200, rule)
}

func GetAuditLogs(c *gin.Context) {

	var logs []models.AuditLog

	config.DB.Order("id desc").Find(&logs)

	c.JSON(200, logs)
}

func GetTasks(c *gin.Context) {

	var tasks []models.Task

	config.DB.Find(&tasks)

	c.JSON(200, tasks)
}