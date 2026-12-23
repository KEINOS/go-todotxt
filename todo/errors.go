package todo

import (
	"errors"
	"fmt"
)

var (
	errNilReader              = errors.New("nil io.Reader")
	errTaskNotFound           = errors.New("task not found")
	errUnrecognizedSortOption = errors.New("unrecognized sort option")
)

// wrapErr adds context to err. It returns nil if err is nil.
// With no arguments, format is used literally.
func wrapErr(err error, format string, arg ...any) error {
	if err == nil {
		return nil
	}

	message := format
	if len(arg) > 0 {
		message = fmt.Sprintf(format, arg...)
	}

	return fmt.Errorf("%s: %w", message, err)
}
