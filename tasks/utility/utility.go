package utility

import (
	"fmt"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/pjx16/go-programs/tasks/model"
	"github.com/pjx16/go-programs/tasks/types"
)

func isValidTaskDescription(d string) bool {
	return utf8.RuneCountInString(d) < 11
}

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

// PrintTasks writes each task to standard output.
func PrintTaskList(tasks []types.FormattedTask) {
	for _, v := range tasks {
		fmt.Printf("%v [", v.ID)
		if v.IsDone {
			fmt.Printf("X] ")
		} else {
			fmt.Printf(" ] ")
		}
		fmt.Printf("%v (%v) %v\n", v.Title, v.Priority, v.Date)
	}
}

// PrintNewTask writes newly created task to standard output.
func PrintNewTask(task types.FormattedTask) {
	fmt.Printf("Added %v: %v [%v]\n", task.ID, task.Title, task.Priority)
}
