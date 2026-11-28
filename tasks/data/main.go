package data

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/pjx16/go-programs/tasks/model"
)

const dataFilePath = "./data.json"

/*
Reads tasks from data.json, keeping only those that match the filters.
A nil filter means "don't filter on this field".
*/
func ReadAll(priority *model.Priority, status *model.Status) ([]model.Task, error) {
	if priority != nil && !priority.IsValid() {
		return nil, fmt.Errorf("invalid priority: %q", *priority)
	}
	if status != nil && !status.IsValid() {
		return nil, fmt.Errorf("invalid status: %d", *status)
	}

	tasks, err := readDataFile()
	if err != nil {
		fmt.Println("file read error:", err)
		return nil, err
	}

	filtered := make([]model.Task, 0, len(tasks))
	for _, t := range tasks {
		if priority != nil && t.Priority != *priority {
			continue
		}
		if status != nil && t.Status != *status {
			continue
		}
		if !t.DeletedAt.IsZero() {
			continue
		}
		filtered = append(filtered, t)
	}

	return filtered, nil
}

func Create(title string, priority model.Priority) (model.Task, error) {
	tasks, err := readDataFile()
	if err != nil {
		fmt.Println("file read error:", err)
		return model.Task{}, err
	}

	now := time.Now()
	var newTask model.Task = model.Task{
		ID: nextID(tasks),
		Status: model.Pending,
		Desc: title,
		Priority: priority,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := writeDataFile(append(tasks, newTask)); err != nil {
		return model.Task{}, err
	}

	return newTask, nil
}


func nextID(tasks []model.Task) uint {
	var highest uint
	for _, t := range tasks {
		if t.ID > highest {
			highest = t.ID
		}
	}
	return highest + 1
}

func readDataFile() ([]model.Task, error) {
	data, err := os.ReadFile(dataFilePath)
	if err != nil {
		return nil, err
	}

	var tasks []model.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		fmt.Println("failed to read data:", err)
		return nil, err
	}

	return tasks, nil
}

func writeDataFile(tasks []model.Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(dataFilePath, data, 0644)
}
