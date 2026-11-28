package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/pjx16/go-programs/tasks/app"
	"github.com/pjx16/go-programs/tasks/model"
	"github.com/pjx16/go-programs/tasks/types"
	"github.com/pjx16/go-programs/tasks/utility"
)

func main() {
	action := os.Args[1:]
	if len(action) < 1 {
		fmt.Println("usage: tasks <add|list|done|delete|stats> [args]")
		os.Exit(1)
	}

	switch action[0] {
	case "add":
		executeAdd()
	case "list":
		executeList()
	case "done":
		executeDone()
	case "delete":
		executeDelete()
	case "stats":
		executeStats()
	default:
		executeInvalidCommand()
	}
}

func executeAdd() {
	if len(os.Args) < 3 {
	fmt.Println("usage: tasks add <title>")
	os.Exit(1)
    }

    title := strings.TrimSpace(os.Args[2])
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	priority := fs.String("p", "medium", "task priority: low, medium, or high")
	fs.Parse(os.Args[3:]) // flags come after the title: tasks add "title" -p high

	if title == "" {
		fmt.Println("error: title cannot be empty")
		os.Exit(1)
	}

	p := model.Priority(*priority)
	if !p.IsValid() {
		fmt.Printf("error: invalid priority %q\n", *priority)
		os.Exit(1)
	}

	task, err := app.AddTask(title, model.Priority(*priority))
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	utility.PrintNewTask(task)
}

func executeList() {
	// Parse the flags after "list". os.Args[1] is the command itself,
	// so the flags start at os.Args[2].
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	pending := fs.Bool("pending", false, "show only pending tasks")
	priority := fs.String("p", "", "filter by priority: low, medium, or high")
	fs.Parse(os.Args[2:])

	var q types.ListQuery

	if *pending {
		s := model.Pending
		q.Status = &s
	}

	if *priority != "" {
		p := model.Priority(*priority)
		if !p.IsValid() {
			fmt.Printf("error: invalid priority %q", *priority)
			os.Exit(1)
		}
		q.Priority = &p
	}

	tasks, err := app.ListTasks(q)
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	if len(tasks) < 1 {
		fmt.Println("No tasks yet.")
		os.Exit(1)
	}

	utility.PrintTaskList(tasks)
}

func executeDone() {}

func executeDelete() {}

func executeStats() {}

func executeInvalidCommand() {
	fmt.Println("Kya be baklandi ke")
}
