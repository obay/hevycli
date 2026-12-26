//go:build darwin || linux

package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/tui/ttytest"
)

// HEV-491: a terminal that answers the colour query late sends the reply while a
// prompt is open. It is not typed text: no letter of it is a key press.
func TestPromptsIgnoreLateColourReply(t *testing.T) {
	options := []SelectOption{{ID: "bash", Title: "Bash"}, {ID: "zsh", Title: "Zsh"}}

	t.Run("select", func(t *testing.T) {
		var selected *SelectOption
		var err error
		ttytest.Run(t, func() { selected, err = Select("Pick a shell", options, "help") },
			ttytest.Step{Wait: "Zsh", Keys: ttytest.ColourReply + "j\r"})
		require.NoError(t, err)
		assert.Equal(t, "zsh", selected.ID)
	})

	t.Run("search select", func(t *testing.T) {
		var selected *SelectOption
		var err error
		config := SearchSelectConfig{Title: "Pick a shell", LoadFunc: func() ([]SelectOption, error) { return options, nil }}
		ttytest.Run(t, func() { selected, err = SearchSelect(config) },
			ttytest.Step{Wait: "Zsh", Keys: ttytest.ColourReply + "zsh\r"})
		require.NoError(t, err)
		assert.Equal(t, "zsh", selected.ID)
	})

	t.Run("text input", func(t *testing.T) {
		var value string
		var err error
		ttytest.Run(t, func() { value, err = TextInput("Folder title", "", "help") },
			ttytest.Step{Wait: "Folder title", Keys: ttytest.ColourReply + "Push\r"})
		require.NoError(t, err)
		assert.Equal(t, "Push", value)
	})
}
