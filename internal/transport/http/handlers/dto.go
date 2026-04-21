package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title         string            `json:"title"`
	Description   string            `json:"description"`
	Status        taskdomain.Status `json:"status"`
	recurrenceDTO `json:"recurrence"`
}

type taskDTO struct {
	ID            int64             `json:"id"`
	Title         string            `json:"title"`
	Description   string            `json:"description"`
	Status        taskdomain.Status `json:"status"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	recurrenceDTO `json:"recurrence"`
}

type recurrenceDTO struct {
	RecurrenceType     taskdomain.RecurrenceType `json:"type"`
	RecurrenceInterval int                       `json:"interval"`
	RecurrenceDays     []int                     `json:"days"`
	RecurrenceDates    []time.Time               `json:"dates"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
		recurrenceDTO: recurrenceDTO{
			RecurrenceType:     task.RecurrenceType,
			RecurrenceInterval: task.RecurrenceInterval,
			RecurrenceDays:     task.RecurrenceDays,
			RecurrenceDates:    task.RecurrenceDates,
		},
	}
}
