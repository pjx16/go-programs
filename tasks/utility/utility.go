package utility

import (
	"fmt"
	"strconv"
	"time"

	"github.com/pjx16/go-programs/tasks/model"
	"github.com/pjx16/go-programs/tasks/types"
)

// ParseRawTaskData converts stored tasks into the form used for display.
func ParseRawTaskData(d []model.Task) ([]types.FormattedTask, error) {
	formattedTasks := make([]types.FormattedTask, 0, len(d))

	for _, v := range d {
		newFt := types.FormattedTask{
			ID:       "#" + strconv.FormatUint(uint64(v.ID), 10),
			IsDone:   v.Status == model.Done,
			Title:    v.Desc,
			Priority: v.Priority,
			Date:     formatDate(v.CreatedAt),
		}
		formattedTasks = append(formattedTasks, newFt)
	}

	return formattedTasks, nil
}

func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// PrintTaskList writes each task to standard output.
func PrintTaskList(tasks []types.FormattedTask) {
	for _, v := range tasks {
		mark := " "
		if v.IsDone {
			mark = "x"
		}
		fmt.Printf("%-4s [%s] %-20s (%-6s)  %s\n", v.ID, mark, v.Title, v.Priority, v.Date)
	}
}

// PrintNewTask writes newly created task to standard output.
func PrintNewTask(task types.FormattedTask) {
	fmt.Printf("Added %v: %v [%v]\n", task.ID, task.Title, task.Priority)
}

// PrintCompletedTask writes a task that was marked as done.
func PrintCompletedTask(task types.FormattedTask) {
	fmt.Printf("Completed %v: %v\n", task.ID, task.Title)
}
