package data
import (
	"os"
	"fmt"
	"github.com/pjx16/go-programs/tasks/model"
	"encoding/json"
)

const dataFilePath = "./data.json"

/*
Reads all tasks from data.json
*/
func ReadAll() ([]model.Task, error){
	data, err := readDataFile();
	if err != nil {
		fmt.Println("file read error:", err)
		return nil, err
	}

	return data, nil
}

func readDataFile() ([]model.Task, error){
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