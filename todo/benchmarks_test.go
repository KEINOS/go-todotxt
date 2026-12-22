package todo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// ============================================================================
//  Benchmarks for Functions
// ============================================================================

func BenchmarkLoadFromPath(b *testing.B) {
	b.ReportAllocs()

	for range b.N {
		_, err := LoadFromPath(testInputTasklist)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseTask(b *testing.B) {
	const s = "x (C) 2014-01-01 Create golang library documentation @Go +go-todotxt due:2014-01-12   "

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		_, err := ParseTask(s)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// ============================================================================
//  Benchmarks for Methods
// ============================================================================

// ----------------------------------------------------------------------------
//  Task
// ----------------------------------------------------------------------------

func BenchmarkTask_String(b *testing.B) {
	s := "x (C) 2014-01-01 Create golang library documentation @Go +go-todotxt due:2014-01-12   "

	task, err := ParseTask(s)
	require.NoError(b, err, "failed to parse task during benchmark")

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		_ = task.String()
	}
}

// ----------------------------------------------------------------------------
//  TaskList
// ----------------------------------------------------------------------------

func BenchmarkTaskList_Filter(b *testing.B) {
	testTasklist, err := LoadFromPath(testInputFilter)
	require.NoError(b, err)

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		_ = testTasklist.
			Filter(FilterNot(FilterCompleted)).
			Filter(FilterByPriority("A"), FilterByPriority("B"))
	}
}

func BenchmarkTaskList_Sort(b *testing.B) {
	// Load the test tasklist
	testTasklist, err := LoadFromPath(testInputSort)
	require.NoError(b, err, "loading test tasklist failed during benchmark")

	b.ReportAllocs()

	working := make(TaskList, len(testTasklist))

	b.ResetTimer()

	for range b.N {
		b.StopTimer()
		copy(working, testTasklist)
		b.StartTimer()

		err := working.Sort(SortPriorityAsc, SortCreatedDateAsc, SortTodoTextDesc)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTaskList_String(b *testing.B) {
	taskList, err := LoadFromPath(testInputTasklist)
	require.NoError(b, err, "failed to load tasklist from path")

	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		_ = taskList.String()
	}
}

// Use inline tags to exercise the rendering path introduced by the #21 fix.
const benchmarkInlineTask = "(B) 2025-01-02 Read @home the notes +work before lunch due:2025-01-10"

func BenchmarkTask_ParseAndString(b *testing.B) {
	b.ReportAllocs()

	for range b.N {
		task, err := ParseTask(benchmarkInlineTask)
		if err != nil {
			b.Fatal(err)
		}

		_ = task.String()
	}
}

func BenchmarkTask_StatusAndString(b *testing.B) {
	task, err := ParseTask(benchmarkInlineTask)
	require.NoError(b, err)

	task.clock = &fakeClock{now: time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)}

	b.Run("Complete", func(b *testing.B) {
		b.ReportAllocs()

		for range b.N {
			working := *task
			working.Complete()
			_ = working.String()
		}
	})

	task.Complete()
	b.Run("Reopen", func(b *testing.B) {
		b.ReportAllocs()

		for range b.N {
			working := *task
			working.Reopen()
			_ = working.String()
		}
	})
}

func BenchmarkTask_Segments(b *testing.B) {
	task, err := ParseTask(benchmarkInlineTask)
	require.NoError(b, err)
	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		_ = task.Segments()
	}
}

func BenchmarkTaskList_LoadFromString(b *testing.B) {
	data, err := os.ReadFile(testInputTasklist)
	require.NoError(b, err)

	input := string(data)
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		_, err := LoadFromString(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTaskList_StringLarge(b *testing.B) {
	const taskCount = 1000

	tasks, err := LoadFromString(strings.Repeat(benchmarkInlineTask+"\n", taskCount))
	require.NoError(b, err)
	b.SetBytes(int64(taskCount * (len(benchmarkInlineTask) + len(NewLine))))
	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		_ = tasks.String()
	}
}

func BenchmarkTaskList_WriteToPath(b *testing.B) {
	tasks, err := LoadFromPath(testInputTasklist)
	require.NoError(b, err)
	path := filepath.Join(b.TempDir(), "todo.txt")
	require.NoError(b, tasks.WriteToPath(path))
	b.ReportAllocs()
	b.ResetTimer()

	for range b.N {
		err := tasks.WriteToPath(path)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkTask_StringVariants(b *testing.B) {
	parsed, err := ParseTask(benchmarkInlineTask)
	require.NoError(b, err)

	edited := *parsed
	edited.Todo = "Review the notes"
	//nolint:exhaustruct_v5 // missing fields are intentional
	constructed := Task{Todo: "Review the notes", Contexts: []string{"home"}, Projects: []string{"work"}}

	for _, tc := range []struct {
		name string
		task Task
	}{
		{name: "ParsedInline", task: *parsed},
		{name: "EditedField", task: edited},
		{name: "Constructed", task: constructed},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()

			for range b.N {
				_ = tc.task.String()
			}
		})
	}
}

func BenchmarkTaskList_Remove(b *testing.B) {
	tasks, err := LoadFromPath(testInputTasklist)
	require.NoError(b, err)

	target := tasks[len(tasks)/2]

	b.Run("ByTask", func(b *testing.B) {
		b.ReportAllocs()

		for range b.N {
			working := tasks

			err := working.RemoveTask(target)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ByID", func(b *testing.B) {
		b.ReportAllocs()

		for range b.N {
			working := tasks

			err := working.RemoveTaskByID(target.ID)
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}
