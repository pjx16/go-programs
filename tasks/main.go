package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/pjx16/go-programs/tasks/app"
	"github.com/pjx16/go-programs/tasks/model"
	"github.com/pjx16/go-programs/tasks/types"
	"github.com/pjx16/go-programs/tasks/utility"
)

const usage = "usage: tasks <add|list|done|delete|stats> [args]"

func main() {
	if len(os.Args) < 2 {
		exitWith(usage)
	}

	args := os.Args[2:]
	var err error
	switch os.Args[1] {
	case "add":
		err = executeAdd(args)
	case "list":
		err = executeList(args)
	case "done":
		err = executeDone(args)
	case "delete":
		err = executeDelete(args)
	case "stats":
		err = executeStats()
	default:
		exitWith(usage)
	}

	if err != nil {
		exitWith("error: " + err.Error())
	}
}

// exitWith prints a message to stderr and exits with a non-zero code.
func exitWith(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	os.Exit(1)
}

// tasks add "<title>" [-p low|medium|high]
func executeAdd(args []string) error {
	if len(args) < 1 || strings.HasPrefix(args[0], "-") {
		return errors.New(`usage: tasks add "<title>" [-p low|medium|high]`)
	}

	fs := flag.NewFlagSet("add", flag.ExitOnError)
	priority := fs.String("p", "medium", "task priority: low, medium, or high")
	fs.Parse(args[1:])

	task, err := app.AddTask(args[0], model.Priority(*priority))
	if err != nil {
		return err
	}
	utility.PrintNewTask(task)
	return nil
}

// tasks list [--pending] [-p low|medium|high]
func executeList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	pending := fs.Bool("pending", false, "show only pending tasks")
	priority := fs.String("p", "", "filter by priority: low, medium, or high")
	fs.Parse(args)

	var q types.ListQuery
	if *pending {
		s := model.Pending
		q.Status = &s
	}
	if *priority != "" {
		p := model.Priority(*priority)
		if !p.IsValid() {
			return fmt.Errorf("invalid priority %q", *priority)
		}
		q.Priority = &p
	}

	tasks, err := app.ListTasks(q)
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		switch {
		case q.Status == nil && q.Priority == nil:
			fmt.Println("No tasks yet.")
		case q.Status != nil && q.Priority == nil:
			fmt.Println("No pending tasks.")
		default:
			fmt.Println("No matching tasks.")
		}
		return nil
	}

	utility.PrintTaskList(tasks)
	return nil
}

// tasks done <id>
func executeDone(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: tasks done <id>")
	}
	id, err := app.ParseID(args[0])
	if err != nil {
		return err
	}

	task, err := app.CompleteTask(id)
	if err != nil {
		return err
	}
	utility.PrintCompletedTask(task)
	return nil
}

// tasks delete <id>
func executeDelete(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: tasks delete <id>")
	}
	id, err := app.ParseID(args[0])
	if err != nil {
		return err
	}

	if err := app.DeleteTask(id); err != nil {
		return err
	}
	fmt.Printf("Deleted #%d\n", id)
	return nil
}

// tasks stats
func executeStats() error {
	s, err := app.GetStats()
	if err != nil {
		return err
	}

	fmt.Printf("Pending: %d  Done: %d\n", s.Pending, s.Done)
	for _, p := range []model.Priority{model.High, model.Medium, model.Low} {
		fmt.Printf("  %-7s %d\n", string(p)+":", s.PendingByPriority[p])
	}
	return nil
}
