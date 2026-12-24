package cmdutil

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pagesFetcher(pages [][]int, calls *[]int) func(int) ([]int, int, int, error) {
	return func(p int) ([]int, int, int, error) {
		*calls = append(*calls, p)
		if p > len(pages) {
			return nil, p, len(pages), nil
		}
		return pages[p-1], p, len(pages), nil
	}
}

func TestFetchAllPages(t *testing.T) {
	t.Run("fetches all pages", func(t *testing.T) {
		var calls []int
		got, err := FetchAllPages(pagesFetcher([][]int{{1, 2}, {3, 4}, {5}}, &calls), nil)
		require.NoError(t, err)
		assert.Equal(t, []int{1, 2, 3, 4, 5}, got)
		assert.Equal(t, []int{1, 2, 3}, calls)
	})

	t.Run("page count zero", func(t *testing.T) {
		var calls []int
		got, err := FetchAllPages(pagesFetcher(nil, &calls), nil)
		require.NoError(t, err)
		assert.Empty(t, got)
		assert.Equal(t, []int{1}, calls)
	})

	t.Run("stop ends paging early", func(t *testing.T) {
		var calls []int
		got, err := FetchAllPages(pagesFetcher([][]int{{1}, {2}, {3}}, &calls), func(page []int) bool {
			return len(page) > 0 && page[0] == 2
		})
		require.NoError(t, err)
		assert.Equal(t, []int{1, 2}, got)
		assert.Equal(t, []int{1, 2}, calls)
	})

	t.Run("empty list reporting page 0", func(t *testing.T) {
		got, err := FetchAllPages(func(p int) ([]int, int, int, error) {
			return nil, 0, 0, nil
		}, nil)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("stop on the last page and on page 1", func(t *testing.T) {
		var calls []int
		got, err := FetchAllPages(pagesFetcher([][]int{{1}, {2}}, &calls), func([]int) bool { return true })
		require.NoError(t, err)
		assert.Equal(t, []int{1}, got)
		assert.Equal(t, []int{1}, calls)

		calls = nil
		got, err = FetchAllPages(pagesFetcher([][]int{{1}}, &calls), func([]int) bool { return true })
		require.NoError(t, err)
		assert.Equal(t, []int{1}, got)
	})

	t.Run("empty page mid-paging", func(t *testing.T) {
		var calls []int
		got, err := FetchAllPages(pagesFetcher([][]int{{1}, {}, {3}}, &calls), nil)
		require.NoError(t, err)
		assert.Equal(t, []int{1, 3}, got)
		assert.Equal(t, []int{1, 2, 3}, calls)
	})

	t.Run("wrong page number", func(t *testing.T) {
		_, err := FetchAllPages(func(p int) ([]int, int, int, error) {
			return []int{1}, 1, 3, nil
		}, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "requested page 2 but the API returned page 1")
	})

	t.Run("nonempty wrong page with page count zero", func(t *testing.T) {
		_, err := FetchAllPages(func(p int) ([]int, int, int, error) {
			return []int{1}, 1, 0, nil
		}, nil)
		assert.NoError(t, err, "page 1 is the requested page")

		_, err = FetchAllPages(func(p int) ([]int, int, int, error) {
			if p == 1 {
				return []int{1}, 1, 2, nil
			}
			return []int{1}, 1, 0, nil
		}, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "requested page 2 but the API returned page 1")
	})

	t.Run("later page drops or shrinks the page count", func(t *testing.T) {
		for name, later := range map[string]func(p int) ([]int, int, int, error){
			"missing count": func(p int) ([]int, int, int, error) { return []int{2}, p, 0, nil },
			"smaller count": func(p int) ([]int, int, int, error) { return []int{2}, p, 2, nil },
			"empty reply":   func(p int) ([]int, int, int, error) { return nil, 0, 0, nil },
		} {
			t.Run(name, func(t *testing.T) {
				_, err := FetchAllPages(func(p int) ([]int, int, int, error) {
					if p == 1 {
						return []int{1}, 1, 3, nil
					}
					return later(p)
				}, nil)
				require.Error(t, err)
			})
		}
	})

	t.Run("page count changes once: fetches again from page 1", func(t *testing.T) {
		for name, tt := range map[string]struct {
			before, after [][]int
			wantCalls     []int
		}{
			"grows": {
				before:    [][]int{{1, 2}, {3}},
				after:     [][]int{{0, 1}, {2, 3}, {4}},
				wantCalls: []int{1, 2, 1, 2, 3},
			},
			"last page disappears": {
				before:    [][]int{{1, 2}, {3}},
				after:     [][]int{{1, 3}},
				wantCalls: []int{1, 2, 1},
			},
			"list becomes empty": {
				before:    [][]int{{1}, {2}},
				after:     nil,
				wantCalls: []int{1, 2, 1},
			},
		} {
			t.Run(name, func(t *testing.T) {
				var calls []int
				first, rest := pagesFetcher(tt.before, &calls), pagesFetcher(tt.after, &calls)
				got, err := FetchAllPages(func(p int) ([]int, int, int, error) {
					if len(calls) == 0 {
						return first(p)
					}
					return rest(p)
				}, nil)
				require.NoError(t, err)
				var want []int
				for _, page := range tt.after {
					want = append(want, page...)
				}
				assert.Equal(t, want, got, "only items of the second try")
				assert.Equal(t, tt.wantCalls, calls)
			})
		}
	})

	t.Run("page count changes again: fails after the second try", func(t *testing.T) {
		var calls []int
		got, err := FetchAllPages(func(p int) ([]int, int, int, error) {
			calls = append(calls, p)
			return []int{p}, p, len(calls) + 1, nil
		}, nil)
		require.Error(t, err)
		assert.Nil(t, got)
		assert.Contains(t, err.Error(), "page 2 reported 5 pages, but page 1 reported 4")
		assert.Contains(t, err.Error(), "run the command again")
		assert.Equal(t, []int{1, 2, 1, 2}, calls)
	})

	t.Run("fetch error", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := FetchAllPages(func(p int) ([]int, int, int, error) {
			return nil, 0, 0, boom
		}, nil)
		assert.ErrorIs(t, err, boom)
	})
}

func TestValidatePageFlags(t *testing.T) {
	tests := []struct {
		name        string
		page, limit int
		max         int
		wantErr     string
	}{
		{"valid", 1, 10, 10, ""},
		{"valid min limit", 3, 1, 10, ""},
		{"valid max 100", 1, 100, 100, ""},
		{"limit zero", 1, 0, 10, "invalid --limit 0: must be between 1 and 10"},
		{"limit above max", 1, 25, 10, "invalid --limit 25: must be between 1 and 10"},
		{"page zero", 0, 5, 10, "invalid --page 0: must be a positive integer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePageFlags(tt.page, tt.limit, tt.max)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Equal(t, tt.wantErr, err.Error())
		})
	}
}

func TestDedupByID(t *testing.T) {
	id := func(s string) string { return s[:1] }
	got := DedupByID([]string{"a1", "b1", "a2", "c1", "b2"}, id)
	assert.Equal(t, []string{"a1", "b1", "c1"}, got, "first occurrence wins, order kept")
	assert.Empty(t, DedupByID[string](nil, id))
}
