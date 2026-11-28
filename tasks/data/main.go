package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/pjx16/go-programs/tasks/model"
)

const dataFilePath = "./data.json"

// file is the on-disk format. NextID is stored separately so that an ID is
// never reused, even after the task with the highest ID is deleted.
type file struct {
	NextID uint         `json:"nextId"`
	Tasks  []model.Task `json:"tasks"`
}

// ReadAll returns the tasks that match the filters. A nil filter is not applied.
func ReadAll(priority *model.Priority, status *model.Status) ([]model.Task, error) {
	f, err := load()
	if err != nil {
		return nil, err
	}

	filtered := make([]model.Task, 0, len(f.Tasks))
	for _, t := range f.Tasks {
		if priority != nil && t.Priority != *priority {
			continue
		}
		if status != nil && t.Status != *status {
			continue
		}
		filtered = append(filtered, t)
	}
	return filtered, nil
}

// Create adds a new pending task with the next free ID and returns it.
func Create(title string, priority model.Priority) (model.Task, error) {
	f, err := load()
	if err != nil {
		return model.Task{}, err
	}

	now := time.Now()
	task := model.Task{
		ID:        f.NextID,
		Status:    model.Pending,
		Desc:      title,
		Priority:  priority,
		CreatedAt: now,
		UpdatedAt: now,
	}
	f.NextID++
	f.Tasks = append(f.Tasks, task)

	if err := save(f); err != nil {
		return model.Task{}, err
	}
	return task, nil
}

// Complete marks the task with the given ID as done and returns it.
func Complete(id uint) (model.Task, error) {
	f, err := load()
	if err != nil {
		return model.Task{}, err
	}

	i := indexOf(f.Tasks, id)
	if i < 0 {
		return model.Task{}, fmt.Errorf("task %d not found", id)
	}
	task := &f.Tasks[i]
	if task.Status == model.Done {
		return model.Task{}, fmt.Errorf("task %d is already done", id)
	}

	task.Status = model.Done
	task.UpdatedAt = time.Now()

	if err := save(f); err != nil {
		return model.Task{}, err
	}
	return *task, nil
}

// Delete permanently removes the task with the given ID.
func Delete(id uint) error {
	f, err := load()
	if err != nil {
		return err
	}

	i := indexOf(f.Tasks, id)
	if i < 0 {
		return fmt.Errorf("task %d not found", id)
	}
	f.Tasks = append(f.Tasks[:i], f.Tasks[i+1:]...)

	return save(f)
}

// load reads the data file. A missing file means an empty store.
func load() (file, error) {
	raw, err := os.ReadFile(dataFilePath)
	if errors.Is(err, os.ErrNotExist) {
		return file{NextID: 1, Tasks: []model.Task{}}, nil
	}
	if err != nil {
		return file{}, fmt.Errorf("cannot read %s: %w", dataFilePath, err)
	}

	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return file{}, corrupt(err)
	}
	if f.Tasks == nil {
		f.Tasks = []model.Task{}
	}
	if err := validate(f); err != nil {
		return file{}, corrupt(err)
	}
	return f, nil
}

// save writes the whole store back to the data file.
func save(f file) error {
	out, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFilePath, append(out, '\n'), 0644)
}

// validate checks the loaded data so that bad values are reported, not used.
func validate(f file) error {
	seen := make(map[uint]bool, len(f.Tasks))
	var highest uint
	for _, t := range f.Tasks {
		if t.ID == 0 {
			return errors.New("a task has no ID")
		}
		if seen[t.ID] {
			return fmt.Errorf("ID %d appears more than once", t.ID)
		}
		seen[t.ID] = true
		if t.ID > highest {
			highest = t.ID
		}
		if !t.Status.IsValid() {
			return fmt.Errorf("task #%d has unknown status %q", t.ID, t.Status)
		}
		if !t.Priority.IsValid() {
			return fmt.Errorf("task #%d has unknown priority %q", t.ID, t.Priority)
		}
	}
	if f.NextID <= highest {
		return fmt.Errorf("nextId %d must be greater than the highest task ID %d", f.NextID, highest)
	}
	return nil
}

func corrupt(err error) error {
	return fmt.Errorf("%s is corrupted: %w", dataFilePath, err)
}

func indexOf(tasks []model.Task, id uint) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}
