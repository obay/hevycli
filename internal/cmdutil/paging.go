package cmdutil

import (
	"errors"
	"fmt"
)

// pageCountError reports a page whose page count differs from page 1's.
type pageCountError struct{ page, got, want int }

func (e *pageCountError) Error() string {
	return fmt.Sprintf("page %d reported %d pages, but page 1 reported %d", e.page, e.got, e.want)
}

// PagesChanged reports whether err says that the page count changed on both tries.
func PagesChanged(err error) bool {
	var changed *pageCountError
	return errors.As(err, &changed)
}

// FetchAllPages calls fetch for page 1, 2, ... until the last page or until
// stop returns true for a page. It returns the items in API order.
//
// fetch returns the items of the requested page, the page number the API
// reported, and the total page count.
//
// It is an error if the API reports a page other than the one requested.
// If a page reports a page count different from the one page 1 reported, the
// list changed while it was being fetched, for example because a saved
// workout started a new page. The items are then dropped and the fetch starts
// again from page 1, once. If the count changes again it is an error, so a
// response that drops page_count or ends early cannot pass for the last page.
// The only exception is an empty feed: page 1 with no items and page count 0.
//
// Paging ends when the requested page is the last one (page >= pageCount).
// stop may be nil; when it returns true for a page, that page is still
// included in the result. After a restart stop sees page 1 again, so it must
// not keep state between calls.
func FetchAllPages[T any](
	fetch func(page int) (items []T, respPage, pageCount int, err error),
	stop func(page []T) bool,
) ([]T, error) {
	items, err := fetchPagesOnce(fetch, stop)
	var changed *pageCountError
	if !errors.As(err, &changed) {
		return items, err
	}
	items, err = fetchPagesOnce(fetch, stop)
	if errors.As(err, &changed) {
		return nil, fmt.Errorf("the number of pages changed during the fetch, and again on the second try: %w; run the command again", err)
	}
	return items, err
}

// fetchPagesOnce is one try of FetchAllPages. It returns a *pageCountError
// when the page count changes.
func fetchPagesOnce[T any](
	fetch func(page int) (items []T, respPage, pageCount int, err error),
	stop func(page []T) bool,
) ([]T, error) {
	var all []T
	total := 0
	for p := 1; ; p++ {
		items, respPage, pageCount, err := fetch(p)
		if err != nil {
			return nil, err
		}
		if p == 1 {
			if pageCount == 0 && len(items) == 0 {
				return nil, nil
			}
			total = pageCount
		}
		if respPage != p {
			return nil, fmt.Errorf("requested page %d but the API returned page %d", p, respPage)
		}
		if pageCount != total {
			return nil, &pageCountError{page: p, got: pageCount, want: total}
		}
		all = append(all, items...)
		if p >= total || (stop != nil && stop(items)) {
			return all, nil
		}
	}
}

// ValidatePageFlags rejects --page and --limit values the API would refuse.
// maxLimit is the largest page size the endpoint accepts.
func ValidatePageFlags(page, limit, maxLimit int) error {
	if limit < 1 || limit > maxLimit {
		return InvalidInputf("invalid --limit %d: must be between 1 and %d", limit, maxLimit)
	}
	if page < 1 {
		return InvalidInputf("invalid --page %d: must be a positive integer", page)
	}
	return nil
}

// DedupByID drops items whose ID was already seen, keeping the first
// occurrence and the original order. A record inserted between page requests
// shifts later records onto the next page, so the same item can arrive twice.
func DedupByID[T any](items []T, id func(T) string) []T {
	seen := make(map[string]bool, len(items))
	out := make([]T, 0, len(items))
	for _, it := range items {
		key := id(it)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, it)
	}
	return out
}
