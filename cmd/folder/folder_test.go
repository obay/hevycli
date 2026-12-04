package folder

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseFolderID(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"42", 42, false},
		{"0", 0, true},
		{"-1", 0, true},
		{"abc", 0, true},
		{"", 0, true},
		{"+5", 5, false},
		{" 42", 0, true},
		{"3.5", 0, true},
		{"99999999999999999999", 0, true},
		{strconv.Itoa(math.MaxInt), math.MaxInt, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, err := parseFolderID(tt.in)
			if tt.wantErr {
				assert.ErrorContains(t, err, "invalid folder ID")
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
