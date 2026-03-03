package task

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

type Status int

const (
	ToDo, MaskToDo Status = iota, 1 << iota // default value ToDo
	InProgress, MaskInProgress
	Done, MaskDone
)

func (s Status) String() string {
    switch s {
    case ToDo:
        return "Not Started"
    case InProgress:
        return "In Progress"
    case Done:
        return "Done"
    default:
        return "Unknown"
    }
}

const (
	filePath = "data.json"
)

type Task struct {
	Id int             		`json:"id"`
	Status Status      		`json:"status"`
	Description string 		`json:"desc"`
	CreatedAt time.Time   	`json:"cat"`
	UpdatedAt time.Time   	`json:"uat"`
}

func (t Task) String() string {
	return fmt.Sprintf("Id: %d\n Description: %s\n Status: %s\n Creation Time: %v\n Update Time: %v\n\n", 
	t.Id, t.Description, t.Status, t.CreatedAt.Truncate(time.Second), t.UpdatedAt.Truncate(time.Second))
}

func LoadTasks() (ret []Task) {
	f, err := os.OpenFile(filePath, os.O_CREATE, 0644)

	if err != nil {
		log.Fatal("Error Opening File", err)
	}

	defer f.Close()

	ret = make([]Task, 0)

	fileBytes, _ := io.ReadAll(f)

	json.Unmarshal(fileBytes, &ret)

	return
}

func SaveTasks(tasks []Task) {
	f, err := os.OpenFile(filePath, os.O_RDWR | os.O_CREATE | os.O_TRUNC, 0644);

	if err != nil {
		log.Fatal("Error Opening File", err)
	}

	defer f.Close()

	fileBytes, err := json.MarshalIndent(tasks, "", "	")
	if err != nil {
		log.Fatal("Error Converting data to json", err)
	}

	n, err := f.Write(fileBytes)
	if err != nil {
		log.Fatal("Error Saving to file", err)
	}

	if n != len(fileBytes) {
		log.Fatal("Missing Data while writing to file")
	}
}