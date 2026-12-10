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
			return page[0] == 2
		})
		require.NoError(t, err)
		assert.Equal(t, []int{1, 2}, got)
		assert.Equal(t, []int{1, 2}, calls)
	})

	t.Run("wrong page number", func(t *testing.T) {
		_, err := FetchAllPages(func(p int) ([]int, int, int, error) {
			return []int{1}, 1, 3, nil
		}, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "requested page 2 but the API returned page 1")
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
