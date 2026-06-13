package tldrpages

import (
	"errors"
	"fmt"
	"strings"
)

// errNotFound is a sentinel returned when the server returns 404.
var errNotFound = errors.New("not found")

// isNotFound reports whether err is a not-found error.
func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errNotFound) {
		return true
	}
	return strings.Contains(err.Error(), "not found") ||
		strings.Contains(err.Error(), "http 404")
}

// NotFoundError wraps a resource identifier.
type NotFoundError struct {
	Resource string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s: not found", e.Resource)
}

func (e *NotFoundError) Is(target error) bool {
	return target == errNotFound
}
