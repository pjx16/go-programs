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

type CreateTaskArgs struct {
	Description string
	Priority    model.Priority
}

type UpdateTaskArgs struct {
	CreateTaskArgs
}
