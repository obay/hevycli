package workout

import (
	"os"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// TestMain turns colour off: the tests compare plain text, and in a colour
// terminal, or in CI, lipgloss would add escape sequences to it.
func TestMain(m *testing.M) {
	lipgloss.SetColorProfile(termenv.Ascii)
	os.Exit(m.Run())
}
