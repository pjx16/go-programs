package app

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/pjx16/go-programs/tasks/data"
	"github.com/pjx16/go-programs/tasks/model"
	"github.com/pjx16/go-programs/tasks/types"
	"github.com/pjx16/go-programs/tasks/utility"
)

// ListTasks returns the tasks that match the query, ready for display.
func ListTasks(q types.ListQuery) ([]types.FormattedTask, error) {
	t, err := data.ReadAll(q.Priority, q.Status)
	if err != nil {
		return nil, err
	}
	return utility.ParseRawTaskData(t)
}

// AddTask creates a pending task. The title is trimmed and must not be empty.
func AddTask(title string, priority model.Priority) (types.FormattedTask, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return types.FormattedTask{}, errors.New("title cannot be empty")
	}
	if !priority.IsValid() {
		return types.FormattedTask{}, fmt.Errorf("invalid priority %q", priority)
	}

	created, err := data.Create(title, priority)
	if err != nil {
		return types.FormattedTask{}, err
	}
	return format(created)
}

// CompleteTask marks a task as done and returns it, ready for display.
func CompleteTask(id uint) (types.FormattedTask, error) {
	done, err := data.Complete(id)
	if err != nil {
		return types.FormattedTask{}, err
	}
	return format(done)
}

// DeleteTask permanently removes a task.
func DeleteTask(id uint) error {
	return data.Delete(id)
}

// GetStats counts tasks by status, and pending tasks by priority.
func GetStats() (types.Stats, error) {
	tasks, err := data.ReadAll(nil, nil)
	if err != nil {
		return types.Stats{}, err
	}

	s := types.Stats{PendingByPriority: map[model.Priority]int{}}
	for _, t := range tasks {
		if t.Status == model.Done {
			s.Done++
			continue
		}
		s.Pending++
		s.PendingByPriority[t.Priority]++
	}
	return s, nil
}

// ParseID converts a command-line argument into a task ID.
func ParseID(s string) (uint, error) {
	n, err := strconv.ParseUint(s, 10, 0)
	if err != nil {
		return 0, fmt.Errorf("invalid id %q", s)
	}
	return uint(n), nil
}

func format(t model.Task) (types.FormattedTask, error) {
	formatted, err := utility.ParseRawTaskData([]model.Task{t})
	if err != nil {
		return types.FormattedTask{}, err
	}
	return formatted[0], nil
}
