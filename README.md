# Golang Reminder System with Audit Trail

A RESTful reminder management system built using Golang, Gin, GORM, MySQL, and Cron Scheduler.

This project allows users to create reminder rules, trigger reminders automatically using a background scheduler, and maintain audit logs for all activities.

---

# Features

- Create reminder rules
- Update reminder rules
- Delete reminder rules
- Activate / deactivate reminder rules
- Background scheduler execution
- Automatic reminder triggering
- Audit trail logging
- Seeded sample tasks
- RESTful APIs
- MySQL database integration

---

# Technologies Used

- Golang
- Gin Framework
- GORM ORM
- MySQL
- robfig/cron Scheduler

---

# Project Structure

```text
golang-reminder-system/

config/         -> Database configuration
controllers/    -> API controller logic
models/         -> Database models
routes/         -> API routes
scheduler/      -> Background reminder scheduler
seed/           -> Sample seeded task data

main.go         -> Application entry point
go.mod          -> Go dependencies
README.md       -> Project documentation
```

# Database Details

## Database Name

reminder_system