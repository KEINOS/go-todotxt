package todo

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWrapErr(t *testing.T) {
	t.Parallel()

	require.NoError(t, wrapErr(nil, "load %s", "todo.txt"))

	for _, test := range []struct {
		format string
		args   []any
		want   string
	}{
		{format: "read 100%", args: nil, want: "read 100%: EOF"},
		{format: "read %s at line %d", args: []any{"todo.txt", 3}, want: "read todo.txt at line 3: EOF"},
	} {
		wrapped := wrapErr(io.EOF, test.format, test.args...)
		require.EqualError(t, wrapped, test.want)
		require.ErrorIs(t, wrapped, io.EOF)
	}
}
