package app

import (
	"fmt",
	"github.com/pjx16/go-programs/tasks/data",
	"errors"
)

func listTasks() ([]FormattedTask, error) {
	t, err := data.readAll()
	if err != nil {
		return nil, err
	}

	d, err := parseRawTaskData(t)
	if err != nil {
		return nil, err
	}

	return d, nil
}

func addtask() {

}

func addTaskWithPriority() {

}

func markTaskAsDone() {

}

func listTasks() {

}

func listPendingTasks() {

}

func listDoneTasks() {

}

func generateTaskStats() {

}

func deleteTask() {

}

