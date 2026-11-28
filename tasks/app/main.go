package app

import (
	"github.com/pjx16/go-programs/tasks/data"
	"github.com/pjx16/go-programs/tasks/model"
	"github.com/pjx16/go-programs/tasks/types"
	"github.com/pjx16/go-programs/tasks/utility"
)

func ListTasks(q types.ListQuery) ([]types.FormattedTask, error) {
	t, err := data.ReadAll(q.Priority, q.Status)
	if err != nil {
		return nil, err
	}

	if len(t) < 1 {
		return []types.FormattedTask{}, nil
	}

	d, err := utility.ParseRawTaskData(t)
	if err != nil {
		return nil, err
	}

	return d, nil
}

func AddTask(title string, priority model.Priority) (types.FormattedTask, error) {
	created, err := data.Create(title, priority)
	if err != nil {
		return types.FormattedTask{}, err
	}

	formatted, err := utility.ParseRawTaskData([]model.Task{created})
	if err != nil {
		return types.FormattedTask{}, err
	}

	return formatted[0], nil
}