package routine

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/obay/hevycli/internal/api"
)

func TestFilterByFolder(t *testing.T) {
	one, two := 1, 2
	routines := []api.Routine{
		{ID: "a", FolderID: &one},
		{ID: "b", FolderID: &two},
		{ID: "c"},
	}
	tests := []struct {
		name string
		id   int
		want []string
	}{
		{"match", 1, []string{"a"}},
		{"no match", 9, nil},
		{"unfoldered never matches", 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, r := range filterByFolder(routines, tt.id) {
				got = append(got, r.ID)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
