package app

import (
	"github.com/pjx16/go-programs/tasks/data"
	"github.com/pjx16/go-programs/tasks/types"
	"github.com/pjx16/go-programs/tasks/utility"
)

func ListTasks(q types.ListQuery) ([]types.FormattedTask, error) {
	// TODO: apply the filters in q (Status, Priority) to the results.
	t, err := data.ReadAll()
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
