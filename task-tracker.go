package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"task-tracker/task"
)

var id int
var tasks []task.Task

// Loads the file into the tasks slice
func setup() {
	tasks = task.LoadTasks()
	for _, value := range tasks {
		id = max(id, value.Id)
	}
}

// Saves the new data into the JSON file
func save() {
	task.SaveTasks(tasks)
}

func findTask(id int) (int, error) {
	for i := range tasks {
		if tasks[i].Id == id {
			return i, nil
		}
	}
	return -1, fmt.Errorf("Task with Id: %d Not Found", id)
}

func AddTask(desc string) {
	id++
	t := task.Task{Id: id,
		Status:      task.ToDo,
		Description: desc,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now()}

	tasks = append(tasks, t)
}

func UpdateTask(id int, desc string, status task.Status) error {
	idx, err := findTask(id)

	if err != nil {
		return err
	}

	tasks[idx].Description = desc
	tasks[idx].Status = status
	tasks[idx].UpdatedAt = time.Now()

	return nil
}

func DeleteTask(id int) error {
	idx, err := findTask(id)

	if err != nil {
		return err
	}

	tasks = slices.Delete(tasks, idx, idx+1)

	return nil
}

func MarkInProgress(id int) error {
	idx, err := findTask(id)

	if err != nil {
		return err
	}

	UpdateTask(id, tasks[idx].Description, task.InProgress)
	return nil
}

func MarkDone(id int) error {
	idx, err := findTask(id)

	if err != nil {
		return err
	}

	UpdateTask(id, tasks[idx].Description, task.Done)
	return nil
}

// List tasks with status that satisfy the mask
func listTasks(mask int) {
	for _, value := range tasks {
		if (mask >> value.Status & 1) == 1 {
			fmt.Println(value)
		}
	}
}

func ListNotDoneTasks() {
	listTasks(int(task.MaskInProgress) | int(task.MaskToDo))
}

func ListDoneTasks() {
	listTasks(int(task.MaskDone))
}

func ListInProgressTasks() {
	listTasks(int(task.MaskInProgress))
}

func ListTasks() {
	listTasks(int(task.MaskInProgress) | int(task.MaskToDo) | int(task.Done))
}

func ShowInterface() {
	fmt.Println("Commands:\nadd description\nupdate id description\ndelete id\nmark id [InProgress, Done]\nlist [all, done, not done, in progress]")
}

func ok() {
	fmt.Println("Success!")
}

func main() {
	setup()
	defer save()

	if len(os.Args) < 2 {
		ShowInterface()
		return;
	}

	switch command := os.Args[1]; command {
		case "add" : {
			var des strings.Builder
			for _, s := range os.Args[2:] {
				des.WriteString(s)
			}
			AddTask(des.String())
			ok()
		}
		case "update" : {
			id, err := strconv.Atoi(os.Args[2])
			if err != nil {
				fmt.Println("Provide an integer id")
				ShowInterface()
				return
			}

			var des strings.Builder
			for _, s := range os.Args[3:] {
				des.WriteString(s)
			}
			UpdateTask(id, des.String(), tasks[id].Status)
			ok()
		}
		case "delete" : {
			id, err := strconv.Atoi(os.Args[2])

			if err != nil {
				panic(err)
			}

			DeleteTask(id)
			ok()
		}
		case "mark" : {
			if len(os.Args) < 4 {
				ShowInterface()
				return
			}

			id, err := strconv.Atoi(os.Args[2])

			if err != nil {
				panic(err)
			}

			switch os.Args[3] {
				case "InProgress" : {
					MarkInProgress(id)
				}
				case "Done" : {
					MarkDone(id)
				}
				default : {
					ShowInterface()
					return
				}
			}
			ok()
		}
		case "list" : {
			var des strings.Builder
			for _, s := range os.Args[2:] {
				des.WriteString(s)
			}
			switch des.String() {
				case "all" : {
					ListTasks()
				} 
				case "done" : {
					ListDoneTasks()
				}
				case "notdone" : {
					ListNotDoneTasks()
				}
				case "inprogress" : {
					ListInProgressTasks()
				}
				default : {
					ShowInterface()
					return
				}
			}
		}
		default : {
			ShowInterface()
			return
		}
	}
}
