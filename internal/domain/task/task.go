package task

import "time"

type Status string
type RecurrenceType string

const (
	RecurrenceNone     RecurrenceType = ""
	RecurrenceDaily    RecurrenceType = "daily"
	RecurrenceMonthly  RecurrenceType = "monthly"
	RecurrenceSpecific RecurrenceType = "specific_dates"
	RecurrenceEven     RecurrenceType = "even_days"
	RecurrenceOdd      RecurrenceType = "odd_days"
)
const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	RecurrenceType     RecurrenceType `json:"recurrence_type"`
	RecurrenceInterval int            `json:"recurrence_interval"`
	RecurrenceDays     []int          `json:"recurrence_days"`
	RecurrenceDates    []time.Time    `json:"recurrence_dates"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

func (t *Task) ShouldOccurOn(date time.Time) bool {
	switch t.RecurrenceType {

	case RecurrenceDaily:
		if t.RecurrenceInterval <= 0 {
			return false
		}
		diff := int(date.Sub(t.CreatedAt).Hours() / 24)
		return diff%t.RecurrenceInterval == 0

	case RecurrenceMonthly:
		for _, d := range t.RecurrenceDays {
			if date.Day() == d {
				return true
			}
		}
		return false

	case RecurrenceSpecific:
		for _, d := range t.RecurrenceDates {
			if sameDay(d, date) {
				return true
			}
		}
		return false

	case RecurrenceEven:
		return date.Day()%2 == 0

	case RecurrenceOdd:
		return date.Day()%2 != 0

	default:
		return true
	}
}

func sameDay(a, b time.Time) bool {
	y1, m1, d1 := a.Date()
	y2, m2, d2 := b.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}
