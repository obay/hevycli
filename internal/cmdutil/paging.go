package cmdutil

import "fmt"

// FetchAllPages calls fetch for page 1, 2, ... until the last page or until
// stop returns true for a page. It returns the items in API order.
//
// fetch returns the items of the requested page, the page number the API
// reported, and the total page count. Paging ends when the requested page is
// the last one (page >= pageCount, or pageCount is 0). It is an error if the
// API reports a page other than the one requested. stop may be nil; when it
// returns true for a page, that page is still included in the result.
func FetchAllPages[T any](
	fetch func(page int) (items []T, respPage, pageCount int, err error),
	stop func(page []T) bool,
) ([]T, error) {
	var all []T
	for p := 1; ; p++ {
		items, respPage, pageCount, err := fetch(p)
		if err != nil {
			return nil, err
		}
		if respPage != p {
			return nil, fmt.Errorf("requested page %d but the API returned page %d", p, respPage)
		}
		all = append(all, items...)
		if p >= pageCount || (stop != nil && stop(items)) {
			return all, nil
		}
	}
}

// ValidatePageFlags rejects --page and --limit values the API would refuse.
// maxLimit is the largest page size the endpoint accepts.
func ValidatePageFlags(page, limit, maxLimit int) error {
	if limit < 1 || limit > maxLimit {
		return fmt.Errorf("invalid --limit %d: must be between 1 and %d", limit, maxLimit)
	}
	if page < 1 {
		return fmt.Errorf("invalid --page %d: must be a positive integer", page)
	}
	return nil
}
