package todo

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ----------------------------------------------------------------------------
//  Issue Fixes Tests
// ----------------------------------------------------------------------------

// Test_Issue21 tests the fix for issue #21 which once parsed the segments loses
// the original task string representation.
func Test_Issue21(t *testing.T) {
	t.Parallel()

	const taskInput = "2025-01-02 testing @inline +project definition for a task @testing time:0s"

	task, err := ParseTask(taskInput)
	require.NoError(t, err,
		"failed to parse task for issue #21 test")

	expect := taskInput
	actual := task.String()
	require.Equal(t, expect, actual,
		"issue #21: task string mismatch")
}

func TestIssue21StatusChanges(t *testing.T) {
	t.Parallel()

	const (
		input     = "2025-01-02 testing @inline +project definition @testing time:0s"
		completed = "x 2025-01-03 " + input
	)

	task, err := ParseTask(input)
	require.NoError(t, err)

	task.clock = &fakeClock{now: time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)}
	task.Complete()
	assert.Equal(t, completed, task.String())
	task.Reopen()
	assert.Equal(t, input, task.String())

	task, err = ParseTask(completed)
	require.NoError(t, err)
	task.Reopen()
	assert.Equal(t, input, task.String())
}

func TestIssue21FileRoundTrip(t *testing.T) {
	t.Parallel()

	const input = "2025-01-02 read @home the notes +work before lunch"

	tasks, err := LoadFromString(input)
	require.NoError(t, err)

	tasks[0].clock = &fakeClock{now: time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)}
	tasks[0].Complete()

	path := filepath.Join(t.TempDir(), "todo.txt")
	require.NoError(t, tasks.WriteToPath(path))
	reloaded, err := LoadFromPath(path)
	require.NoError(t, err)
	require.Len(t, reloaded, 1)
	require.Equal(t, "x 2025-01-03 "+input, reloaded[0].String())

	reloaded[0].Reopen()
	require.NoError(t, reloaded.WriteToPath(path))
	reloaded, err = LoadFromPath(path)
	require.NoError(t, err)
	require.Len(t, reloaded, 1)
	require.Equal(t, input, reloaded[0].String())
}

func TestIssue21DirectFieldEdits(t *testing.T) {
	t.Parallel()

	task, err := ParseTask("read @home the notes +work before lunch")
	require.NoError(t, err)

	task.Todo = "Review the notes"
	task.Contexts[0] = "office"
	task.Projects[0] = "planning"
	require.Equal(t, "Review the notes @office +planning", task.String())
}

func TestTaskStringKeepsCompletionLikeBody(t *testing.T) {
	t.Parallel()

	task, err := ParseTask("x 2025-01-02 x read @home the notes")
	require.NoError(t, err)
	require.Equal(t, "read the notes", task.Todo)
	require.Equal(t, "x 2025-01-02 x read @home the notes", task.String())

	task.Reopen()
	require.Equal(t, "x read @home the notes", task.String())
}

func TestTaskStringUsesEditedOriginalAndTags(t *testing.T) {
	t.Parallel()

	task, err := ParseTask("read @home +work the notes time:0s")
	require.NoError(t, err)

	task.Original = "read +work @home the notes time:0s"
	require.Equal(t, task.Original, task.String())

	copied := *task
	copied.AdditionalTags["time"] = "1s"

	require.Equal(t, "read the notes @home +work time:1s", task.String())
}

func TestParseTaskKeepsEmbeddedTagMarkers(t *testing.T) {
	t.Parallel()

	const input = "Email dev@example.com about C++ : follow-up"

	task, err := ParseTask(input)
	require.NoError(t, err)
	require.Nil(t, task.Contexts)
	require.Nil(t, task.Projects)
	require.Nil(t, task.AdditionalTags)
	require.Equal(t, input, task.Todo)
	require.Equal(t, input, task.String())
}
