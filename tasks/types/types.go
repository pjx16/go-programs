package types

import "github.com/pjx16/go-programs/tasks/model"

type FormattedTask struct {
	ID       string
	IsDone   bool
	Title    string
	Priority model.Priority
	Date     string
}

// ListQuery uses pointers so that nil means "no filter". A plain
// model.Status would default to Pending (zero value) and always filter.
type ListQuery struct {
	Status   *model.Status
	Priority *model.Priority
}

// Stats counts tasks by status, and pending tasks by priority.
type Stats struct {
	Pending           int
	Done              int
	PendingByPriority map[model.Priority]int
}

type CreateTaskArgs struct {
	Description string
	Priority    model.Priority
}

type UpdateTaskArgs struct {
	CreateTaskArgs
}
