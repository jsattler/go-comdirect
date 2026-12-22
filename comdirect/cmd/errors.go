package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
)

const (
	exitFailure       = 1
	exitUsage         = 2
	exitTarget        = 3
	exitLoginRequired = 4
	exitInterrupted   = 130
)

// exitError is an error that ends the CLI with a specific exit code.
type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string { return e.err.Error() }

func (e *exitError) Unwrap() error { return e.err }

func usageErrorf(format string, args ...any) error {
	return &exitError{code: exitUsage, err: fmt.Errorf(format, args...)}
}

func targetErrorf(format string, args ...any) error {
	return &exitError{code: exitTarget, err: fmt.Errorf(format, args...)}
}

func loginRequiredErrorf(format string, args ...any) error {
	return &exitError{code: exitLoginRequired, err: fmt.Errorf(format, args...)}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, context.Canceled) {
		return exitInterrupted
	}
	var exitErr *exitError
	if errors.As(err, &exitErr) {
		return exitErr.code
	}
	if errors.Is(err, comdirect.ErrNotAuthenticated) {
		return exitLoginRequired
	}
	var responseErr *comdirect.ResponseError
	if errors.As(err, &responseErr) {
		switch responseErr.StatusCode {
		case http.StatusUnauthorized:
			return exitLoginRequired
		case http.StatusNotFound:
			return exitTarget
		}
	}
	return exitFailure
}
