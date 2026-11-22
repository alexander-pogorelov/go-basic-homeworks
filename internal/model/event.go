package model

import (
	"fmt"
	"time"
)

// TaskEvent — тип события над задачей.
type TaskEvent string

const (
	// TaskAdded событие создания новой задачи
	TaskAdded TaskEvent = "task_added"
	// TaskUpdated событие редактирования задачи
	TaskUpdated TaskEvent = "task_updated"
	// TaskDeleted событие удаления задачи
	TaskDeleted TaskEvent = "task_deleted"
)

// Event — уведомление о произошедшем изменении.
type Event struct {
	taskEvent TaskEvent
	task      *Task
	timestamp time.Time
}

// NewEvent создаёт событие с текущей меткой времени.
func NewEvent(taskEvent TaskEvent, task *Task) Event {
	return Event{
		taskEvent: taskEvent,
		task:      task,
		timestamp: time.Now(),
	}
}

// Type возвращает тип события.
func (e Event) Type() TaskEvent {
	return e.taskEvent
}

// Task возвращает задачу, к которой относится событие.
func (e Event) Task() *Task {
	return e.task
}

// Timestamp возвращает время возникновения события.
func (e Event) Timestamp() time.Time {
	return e.timestamp
}

// String возвращает строковое представление события для лога.
func (e Event) String() string {
	if e.task == nil {
		return fmt.Sprintf("[%s] %s", e.timestamp.Format(time.RFC3339), e.taskEvent)
	}
	return fmt.Sprintf("\n[%s] %s | id=%d, title=%q, status=%q",
		e.timestamp.Format(time.RFC3339),
		e.taskEvent,
		e.task.ID(),
		e.task.Title(),
		e.task.Status(),
	)
}
