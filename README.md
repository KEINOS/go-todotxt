<!-- markdownlint-disable MD033 MD050 -->
# go-todotxt

[![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/KEINOS/go-todotxt)](https://github.com/KEINOS/go-todotxt/blob/main/go.mod "Supported minimum version")
[![Go Reference](https://pkg.go.dev/badge/github.com/KEINOS/go-todotxt.svg)](https://pkg.go.dev/github.com/KEINOS/go-todotxt/todo "View document")
[![License](https://img.shields.io/github/license/KEINOS/go-todotxt)](https://github.com/KEINOS/go-todotxt/blob/master/LICENSE)

`github.com/KEINOS/go-todotxt` is a Go package for parsing and editing todo.txt files, a [text format for task annotations](https://github.com/todotxt/todo.txt) designed by [Gina Trapani](https://github.com/ginatrapani).

> [!NOTE]
> This package builds on the following projects and adds support for custom sorting.
>
> - [**todotxt**](https://github.com/1set/todotxt) from [Kevin Tang](https://github.com/vt128)
> - [**go-todotxt**](https://github.com/JamesClonk/go-todotxt) from [Fabio Berchtold](https://github.com/JamesClonk)

---

> [!NOTE]
>
> - v1.3.0 fixes a bug that reordered task text or inline tags when a task's status changed ([#21](https://github.com/KEINOS/go-todotxt/issues/21)).
> - See the [v1.3.0 release notes](CHANGELOG.md#v130) for the new API and the change to file permissions.

## Requirements

- Go 1.22 or later
- Even tough the tests uses [Testify](https://github.com/stretchr/testify), the library itself uses only the Go standard library

## Usage

```sh
# Download the package.
go get "github.com/KEINOS/go-todotxt"
```

```go
// Import the package.
import "github.com/KEINOS/go-todotxt/todo"
```

```go
func Example() {
    // Load tasks from a string.
    // To load tasks from a file, use LoadFromFile().
    tasks, err := todo.LoadFromString(`
        (A) Call Mom @Phone +Family
        x (A) Schedule annual checkup +Health
        (C) Add cover sheets @Office +TPSReports
        Plan backyard herb garden @Home
        Pick up milk @GroceryStore
        Research self-publishing services +Novel @Computer
        x Download Todo.txt mobile app @Phone
        (A) This task was due before yesterday due:2020-11-15
    `)
    if err != nil {
        log.Fatal(err)
    }

    // Add a new task.
    newTask, err := todo.ParseTask("(B) Outline chapter 5 @Computer +Novel")
    if err != nil {
        log.Fatal(err)
    }

    tasks.AddTask(newTask) // append to the end of the list

    // Sort tasks by priority and then by context in ascending order.
    if err := tasks.Sort(todo.SortPriorityAsc, todo.SortContextAsc); err != nil {
        log.Fatal(err)
    }

    // AND filter.
    // Get tasks that have any priority AND are not completed AND are not overdue.
    filteredTasks := tasks.
        Filter(todo.FilterHasPriority).
        Filter(todo.FilterNotCompleted).
        Filter(todo.FilterNot(todo.FilterOverdue)) // NOT overdue

    // OR filter.
    // Filter the above tasks with priority "A" OR has project "Novel" OR has
    // context "Office".
    filteredTasks = filteredTasks.Filter(
        todo.FilterByPriority("A"),     // has (A)
        todo.FilterByProject("Novel"),  // has +Novel
        todo.FilterByContext("Office"), // has @Office
    )

    // Print the filtered tasks.
    for _, task := range filteredTasks {
        fmt.Println(task.String())
    }
    // Output:
    // (A) Call Mom @Phone +Family
    // (B) Outline chapter 5 @Computer +Novel
    // (C) Add cover sheets @Office +TPSReports
}
```

```go
func ExampleTaskList_CustomSort() {
    tasks, err := todo.LoadFromString(`
        Task 3
        Task 1
        Task 4
        Task 2
    `)
    if err != nil {
        log.Fatal(err)
    }

    // customFunc returns true if taskA is less than taskB.
    customFunc := func(taskA, taskB todo.Task) bool {
        // Compare strings of the text part of the task.
        return taskA.Todo < taskB.Todo
    }

    tasks.CustomSort(customFunc)

    fmt.Println(tasks[0].Todo)
    fmt.Println(tasks[1].Todo)
    fmt.Println(tasks[2].Todo)
    fmt.Println(tasks[3].Todo)
    // Output:
    // Task 1
    // Task 2
    // Task 3
    // Task 4
}
```

## Todo.txt format

![Todo.txt format description](https://raw.githubusercontent.com/todotxt/todo.txt/master/description.svg "Todo.txt format description")

- Image from: [https://github.com/todotxt/todo.txt](https://github.com/todotxt/todo.txt)

## Contributing

[![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/KEINOS/go-todotxt)](https://github.com/KEINOS/go-todotxt/blob/main/go.mod "Supported minimum version")
[![Go Reference](https://pkg.go.dev/badge/github.com/KEINOS/go-todotxt.svg)](https://pkg.go.dev/github.com/KEINOS/go-todotxt/todo "View document")

Contributions are welcome. The unit tests can help you verify your changes.

- Branch to Pull request: `main`
  - Do not PR to `original` branch. The `original` branch preserves a copy of the [upstream repository](https://github.com/1set/todotxt) for reference and upstream contributions.
- [Open an issue](https://github.com/KEINOS/go-todotxt/issues)
  - Include a minimal reproducible example if possible so we can diagnose the issue faster.
- [CI](https://en.wikipedia.org/wiki/Continuous_integration)/[CD](https://en.wikipedia.org/wiki/Continuous_delivery):
  - GitHub Actions runs the following checks on pushes and pull requests. Make sure they pass before requesting a review.
    - Unit tests on Go 1.22 through the latest release
    - Unit tests on Linux, macOS, and Windows
    - Static analysis with [golangci-lint](https://golangci-lint.run/).
      - Configuration: [.golangci.yml](./.golangci.yml)
  - To **run the checks locally**, install Go 1.22 or later, a C compiler for race detection, and [golangci-lint](https://golangci-lint.run/). The [Makefile](./Makefile) tests both the pinned minimum toolchain and your installed Go version.

    ```bash
    # Runs unit tests on Go 1.22 to latest and `golangci-lint` check.
    make test
    ```

## Build status

[![UnitTests](https://github.com/KEINOS/go-todotxt/actions/workflows/unit-tests.yml/badge.svg)](https://github.com/KEINOS/go-todotxt/actions/workflows/unit-tests.yml)
[![golangci-lint](https://github.com/KEINOS/go-todotxt/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/KEINOS/go-todotxt/actions/workflows/golangci-lint.yml)
[![CodeQL-Analysis](https://github.com/KEINOS/go-todotxt/actions/workflows/codeQL-analysis.yml/badge.svg)](https://github.com/KEINOS/go-todotxt/actions/workflows/codeQL-analysis.yml)
[![PlatformTests](https://github.com/KEINOS/go-todotxt/actions/workflows/platform-tests.yml/badge.svg)](https://github.com/KEINOS/go-todotxt/actions/workflows/platform-tests.yml "Tests on Win, macOS and Linux")

[![codecov](https://codecov.io/gh/KEINOS/go-todotxt/branch/main/graph/badge.svg?token=JVY7WUeUFz)](https://codecov.io/gh/KEINOS/go-todotxt)

## License and Credits

- MIT License. Copyright (c) 2022-2026 [KEINOS and the go-todotxt contributors](https://github.com/KEINOS/go-todotxt/graphs/contributors) with thanks to Kevin Tang, Fabio Berchtold and Gina Trapani.
- This package draws on the following projects:
  - Upstream: [**todotxt**](https://github.com/1set/todotxt) authored by [Kevin Tang](https://github.com/vt128) @ [MIT](https://github.com/1set/todotxt/blob/master/LICENSE)
  - Earlier upstream: [**go-todotxt**](https://github.com/JamesClonk/go-todotxt) authored by [Fabio Berchtold](https://github.com/JamesClonk) @ [MPL-2.0](https://github.com/JamesClonk/go-todotxt/blob/master/LICENSE)
  - Origin: [**todo.txt**](https://github.com/todotxt/todo.txt) is a task format designed by [Gina Trapani](https://github.com/ginatrapani). @ [GPL-3.0](https://github.com/todotxt/todo.txt/blob/master/LICENSE)
