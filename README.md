# Go Basics

A set of small, hands-on projects designed to build up Go fundamentals, stepping toward a full finance app. Each project introduces a few new concepts on top of the last one. Do them in order — don't skip ahead, since later projects assume you're comfortable with earlier concepts.

Coming from Python/JS/Ruby, the biggest mental shifts to watch for across all these projects:
- **Static typing, checked at compile time** — the compiler catches mistakes before runtime
- **No exceptions** — errors are returned as values (`result, err := doSomething()`), and you're forced to check them
- **No classes** — structs (data) + interfaces (behavior) + composition, instead of inheritance
- **Explicit value vs pointer semantics** — you choose when data is copied vs shared
- **Concurrency as a first-class citizen** — goroutines and channels, not `async/await`

---

## Project 1: CLI Currency Converter
Convert an amount between currencies using a hardcoded rate table (no external API yet).

**Concepts introduced:**
- Basic syntax: variables, functions, control flow
- Structs
- Maps (including nested maps)
- The error-as-value pattern instead of try/catch
- Go module basics (`go.mod`, `package main`)
- CLI argument/flag parsing (`flag` package)

---

## Project 2: CLI To-Do Manager
A CLI tool that adds, lists, completes, and deletes tasks, persisting them to a local JSON file.

**Concepts introduced:**
- Slices of structs
- Methods on structs
- Named types with constants (enum-style values, using `iota` and string-based constants)
- Time values and formatting (`time` package)
- File I/O and JSON encoding/decoding (`encoding/json`)

---

## Project 3: CLI Expense Tracker
A CLI tool that adds, lists, and deletes expenses, persisting them to a local JSON file.

**Concepts introduced:**
- Slices
- File I/O (reading/writing local files)
- JSON encoding/decoding (`encoding/json`)
- Structuring a slightly larger `main.go` (or splitting into multiple files within `package main`)

---

## Project 4: Live Exchange-Rate Fetcher
Rebuild the currency converter, but fetch live rates from a public exchange-rate API instead of a hardcoded map.

**Concepts introduced:**
- Interfaces
- HTTP client (`net/http`)
- `defer`
- Pointers vs values
- Handling external API failures as errors (network errors, bad status codes, JSON parse errors)

---

## Project 5: Concurrent Stock-Price Fetcher
Fetch prices for multiple stock tickers concurrently instead of one at a time, and print results as they arrive.

**Concepts introduced:**
- Goroutines
- Channels
- `sync.WaitGroup`
- Race conditions and how Go's race detector (`go run -race`) helps catch them

---

## Project 6: Small REST API
Expose the expense tracker (Project 3) as an HTTP service instead of a CLI tool.

**Concepts introduced:**
- `net/http` routing (or a lightweight router)
- Middleware
- Request/response JSON handling
- Basic testing in Go (`testing` package, table-driven tests)

---

## After This Ladder

By the end of Project 6, you'll have touched enough of Go's core mechanics — types, errors, structs/interfaces, concurrency, HTTP, and testing — to start the real finance app as a proper Go service.

## How to Use This Repo

Each project should live in its own subfolder with its own `go.mod`, e.g.:

```
go-basics/
├── cli-currency-converter/
├── tasks/
├── cli-expense-tracker/
├── live-rate-fetcher/
├── concurrent-stock-fetcher/
├── rest-api/
└── README.md
```

Update the status checkboxes above as you complete each one.