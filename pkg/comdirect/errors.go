package comdirect

import (
	"errors"
	"fmt"
)

// ErrNotAuthenticated is returned when a request needs an authentication that is missing or expired.
var ErrNotAuthenticated = errors.New("comdirect: authentication is expired or not initialized")

// maxErrorBodySize limits how much of an error response body is kept in a ResponseError.
const maxErrorBodySize = 4096

// ResponseError is returned when the comdirect REST API responds with a non-2xx status code.
type ResponseError struct {
	StatusCode int
	Status     string
	Body       string
}

func (e *ResponseError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("comdirect: unexpected response status %s", e.Status)
	}
	return fmt.Sprintf("comdirect: unexpected response status %s: %s", e.Status, e.Body)
}
