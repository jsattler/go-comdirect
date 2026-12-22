package cmd

import (
	"errors"
	"reflect"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
)

// fetchPages collects up to limit values, or all values if limit is 0. It returns them with the
// total number of matches. fetch returns the page that starts at the index first. The API may
// return fewer or more values than needed.
func fetchPages[T any](limit int, fetch func(first int) ([]T, comdirect.Paging, error)) ([]T, int, error) {
	values := []T{}
	var previous []T
	for {
		page, paging, err := fetch(len(values))
		if err != nil {
			return nil, 0, err
		}
		if len(page) > 0 && reflect.DeepEqual(page, previous) {
			return nil, 0, errors.New("comdirect returned the same page twice")
		}
		previous = page
		values = append(values, page...)
		if limit > 0 && len(values) >= limit {
			return values[:limit], paging.Matches, nil
		}
		if len(page) == 0 || len(values) >= paging.Matches {
			return values, paging.Matches, nil
		}
	}
}
