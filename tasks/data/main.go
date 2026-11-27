package data
import (
	"errors",
	"os",
	"fmt",
	"encoding/json",
	"time"
)

const dataFilePath = "./data.json"

/*
Creates new task in data.json
*/
func create(task CreateTaskArgs) error {
	if !isValidTaskDescription(task.description)
	return errors.New("Task must be less than 10 characters")

	data, err := readDataFile();
	if err != nil {
		fmt.Println("file read error:", err)
		return err
	}

	const newTask Task = {
		id: len(data) + 1,
		status: Pending,
		desc: task.description,
		priority: task.priority
		createdAt: time.Now(),
		updatedAt: time.Now(),
		deletedAt: nil
	}

	writeErr := writeDataFile(append(data, newTask))
}

/*
Reads all tasks from data.json
*/
func readAll() ([]Task, error){
	data, err := readDataFile();
	if err != nil {
		fmt.Println("file read error:", err)
		return err
	}

	return data, nil
}

/*
Reads a task by id from data.json
*/
func readOne(id uint) (Task, error) {
	data, err := readDataFile();
	if err != nil {
		fmt.Println("file read error:", err)
		return err
	}

	task, err := searchTask(id, &data)
	if err != nil {
		return nil, erros.New("Failed to retrieve note")
	}

	if err == nil && len(task) <= 0{
		return nil, fmt.Error("Task not found for id: %s", id)
	}

	return task, nil
}

/*
Updates a task in data.json for specified id
*/
func update(id uint, task UpdateTaskArgs) {
	task, err := searchTask(id, &data)
	if err != nil {
		return nil, erros.New("Failed to retrieve note")
	}

	if err == nil && len(task) <= 0{
		return nil, fmt.Error("Task not found for id: %s", id)
	}

	data, err := readDataFile();
	if err != nil {
		fmt.Println("file read error:", err)
		return err
	}

	updatedTask := task
	updatedTask.desc = task.description
	updatedTask.priority = task.priority

	writeErr := writeDataFile(append(data, updatedTask))
}

func delete(){

}

func searchTask(taskId uint, *tasks []Task) (Task, error) {

}

func sortTasksById(t []Task)([]Task, error){
	for(i := 0; i < len(t); i++){
		currId := t[i].id
		nextId :=
	}
}

func readDataFile() ([]Task, error){
	data, err := os.ReadFile(dataFilePath)
	if err != nil {
		return nil, err
	}
	
	var tasks []Task
	if err := json.Unmarshal(data.tasks, &tasks); err != nil {
		fmt.Println("failed to read data:", err)
		return nil, err
	}

	return tasks, nil
}

func writeDataFile(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}

	return os.WriteFile(dataFilePath, data, 0644)
}