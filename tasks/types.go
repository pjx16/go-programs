package tasks

import ("time")

type Priority string

const (
	High Priority = "high"
	Medium Priority = "medium"
	Low Priority = "low"
)

type Status int

const (
	Done Status = 1
	Pending Status = 0
)

type Task struct {
	id uint
	status Status
	desc string
	priority Priority
	createdAt time.Time
	updatedAt time.Time
	deletedAt time.Time 
}

type FormattedTask struct {
	id string
	isDone bool
	title string
	priority string
	date: string
}

func (p Priority) isValidPriority() bool {
	switch p {
	case High, Medium, Low:
		return true
	}
	return false
}

func (s Status) isValidStatus() bool {
	switch s {
	case Done, Pending: 
	return true
	}
	return false
}

type CreateTaskArgs struct {
	description string
	priority string
}

type UpdateTaskArgs struct {
	CreateTaskArgs
}

