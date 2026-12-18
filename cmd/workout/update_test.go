package workout

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

func TestValidateWorkoutUpdate(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr bool
		private bool
	}{
		{name: "private true", file: `{"workout": {"title": "A", "is_private": true}}`, private: true},
		{name: "private false", file: `{"workout": {"title": "A", "is_private": false}}`},
		{name: "omitted", file: `{"workout": {"title": "A"}}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req api.UpdateWorkoutRequest
			require.NoError(t, json.Unmarshal([]byte(tt.file), &req))

			err := validateWorkoutUpdate(&req)
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), `"is_private" is required`)
				return
			}
			require.NoError(t, err)

			// The value must reach the request body, including an explicit false.
			body, err := json.Marshal(req)
			require.NoError(t, err)
			var sent struct {
				Workout map[string]any `json:"workout"`
			}
			require.NoError(t, json.Unmarshal(body, &sent))
			assert.Equal(t, tt.private, sent.Workout["is_private"])
		})
	}
}
