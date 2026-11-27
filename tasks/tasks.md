# `tasks`, a command-line to-do manager

You're building a command-line tool for managing a personal to-do list. How you design it is up to you: the types, the files, the packages, how data is stored. Below is only **what it must do**.

---

## Functional requirements

### FR1: Add a task
- A user can add a task with a title and an optional priority: **low**, **medium**, or **high**.
- If no priority is given, it defaults to **medium**.
- Each task gets a unique numeric ID. IDs start at 1 and are **never reused**, even after a task is deleted.
- The tool records when each task was created.

### FR2: List tasks
- A user can see all tasks, ordered by ID, with each task's ID, status, title, priority and creation date.
- A user can choose to see only **pending** tasks.
- If there are no tasks, the tool says so.

### FR3: Complete a task
- A user can mark a task as done by its ID.

### FR4: Delete a task
- A user can permanently remove a task by its ID.

### FR5: Statistics
- A user can see how many tasks are pending and how many are done, plus a breakdown of pending tasks by priority.

### FR6: Persistence
- Tasks survive between runs of the program.
- The saved data must be **human-readable**, and priorities must appear as words (`"high"`), not numbers.
- On the first run, when no saved data exists yet, the tool starts empty without complaining.

### FR7: Errors
The tool must reject each of these with a clear message:
- an empty or whitespace-only title
- an unknown priority
- an ID that isn't a number
- an ID that doesn't exist
- completing a task that's already done
- an unknown command, or no command at all (show usage)
- saved data that's corrupted (say which file is bad and why)

Errors go to **stderr**, and the program exits with a **non-zero** code. Success exits with **0**.

---

## Expected behavior

These show what the user sees. Your formatting can differ, but the information shown must be the same.

```
$ tasks list
No tasks yet.

$ tasks add "Read Go spec" -p high
Added #1: Read Go spec [high]

$ tasks add "Write tests"
Added #2: Write tests [medium]

$ tasks add "Clean desk" -p low
Added #3: Clean desk [low]

$ tasks done 2
Completed #2: Write tests

$ tasks list
#1  [ ] Read Go spec   (high)    2026-11-27
#2  [x] Write tests    (medium)  2026-11-27
#3  [ ] Clean desk     (low)     2026-11-27

$ tasks list --pending
#1  [ ] Read Go spec   (high)    2026-11-27
#3  [ ] Clean desk     (low)     2026-11-27

$ tasks stats
Pending: 2  Done: 1
  high:   1
  medium: 0
  low:    1

$ tasks delete 3
Deleted #3

$ tasks add "Buy coffee"
Added #4: Buy coffee [medium]

$ tasks done 99
error: task 99 not found

$ tasks done 2
error: task 2 is already done

$ tasks add "   "
error: title cannot be empty

$ tasks add "X" -p urgent
error: invalid priority "urgent"

$ tasks done abc
error: invalid id "abc"

$ tasks
usage: tasks <add|list|done|delete|stats> [args]
```

---

## Non-functional requirements

- Write it in Go, using only the standard library.
- It must include automated tests that prove FR1–FR7 work, including the error cases.
- `go vet` must report nothing.

---

## Acceptance

I'll test your submission by running the scenario above from a clean directory, then deleting or corrupting the saved data and running it again. Send me the code when it's working, and I'll review your design choices as well as whether it's correct.