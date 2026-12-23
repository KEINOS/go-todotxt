# Release notes

## v1.3.0

- Preserve the original order of task text and inline tags when changing task status or reading and writing a task. [Issue #21](https://github.com/KEINOS/go-todotxt/issues/21)
- Add `todo.Clock` and `todo.NewTaskWithClock` so callers can supply a clock.
- `TaskList.WriteToPath` now creates new files with mode `0600` (owner read and write). The previous mode was `0640`, which also allowed group reads. Existing files keep their permissions.
