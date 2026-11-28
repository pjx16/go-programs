package main

import (
	"flag"
	"fmt"
	"os"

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
	fmt.Println("Adding....")
}

func executeList() {
	// Parse the flags after "list". os.Args[1] is the command itself,
	// so the flags start at os.Args[2].
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	pending := fs.String("pending", "", "filter by status: pending or done")
	priority := fs.String("p", "", "filter by priority: low, medium, or high")
	fs.Parse(os.Args[2:])

	var q types.ListQuery

	switch *pending {
	case "":
		// no status filter
	case "pending":
		s := model.Pending
		q.Status = &s
	case "done":
		s := model.Done
		q.Status = &s
	default:
		fmt.Println("Invalid status: choose pending or done")
		os.Exit(1)
	}

	if *priority != "" {
		p := model.Priority(*priority)
		if !p.IsValid() {
			fmt.Println("Invalid priority: choose from low, medium, or high")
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

	utility.PrintTasks(tasks)
}

func executeDone() {}

func executeDelete() {}

func executeStats() {}

func executeInvalidCommand() {
	fmt.Println("Kya be baklandi ke")
}
