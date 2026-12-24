package cmd

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// HEV-163: the lists cut long titles between whole visible characters, and
// measure them in terminal columns, where an emoji or a Japanese character
// takes two.
func TestListsCutLongTitlesByVisibleCharacter(t *testing.T) {
	const (
		flag   = "🇨🇦"              // two code points
		family = "👨\u200d👩\u200d👧" // five code points
		accent = "e\u0301"         // e and a separate accent mark
	)
	commands := []struct {
		name  string
		args  []string
		width int
		body  string
	}{
		{"workout list", []string{"workout", "list"}, 30,
			`{"page":1,"page_count":1,"workouts":[{"id":"ID1","title":%q,"start_time":"2024-12-18T12:00:00Z","end_time":"2024-12-18T13:00:00Z"}]}`},
		{"routine list", []string{"routine", "list"}, 30,
			`{"page":1,"page_count":1,"routines":[{"id":"ID1","title":%q}]}`},
		{"exercise list", []string{"exercise", "list"}, 30,
			`{"page":1,"page_count":1,"exercise_templates":[{"id":"ID1","title":%q}]}`},
		{"exercise search", []string{"exercise", "search", "a"}, 35,
			`{"page":1,"page_count":1,"exercise_templates":[{"id":"ID1","title":%q}]}`},
	}
	for _, c := range commands {
		kept := c.width - len("...")
		// Every title starts with "a", which is what the search looks for.
		a := func(n int) string { return strings.Repeat("a", n) }
		titles := []struct{ name, title, want string }{
			{"flag at the cut", a(kept-1) + strings.Repeat(flag, 3), a(kept-1) + "..."},
			{"flag before the cut", a(kept-2) + strings.Repeat(flag, 3), a(kept-2) + flag + "..."},
			{"family at the cut", a(kept-2) + strings.Repeat(family, 3), a(kept-2) + family + "..."},
			{"separate accent at the cut", a(kept-1) + strings.Repeat(accent, 5), a(kept-1) + accent + "..."},
			{"separate accents that fit", a(1) + strings.Repeat(accent, c.width-1), a(1) + strings.Repeat(accent, c.width-1)},
			{"double-width characters", a(1) + strings.Repeat("腕", c.width), a(1) + strings.Repeat("腕", (kept-1)/2) + "..."},
			{"ASCII, one too long", a(c.width + 1), a(kept) + "..."},
			{"ASCII that fits", a(c.width), a(c.width)},
		}
		for _, tt := range titles {
			t.Run(c.name+"/"+tt.name, func(t *testing.T) {
				t.Parallel()
				server := newFakeAPI(t, respond(http.StatusOK, fmt.Sprintf(c.body, tt.title)))

				res := newCLI(t, server.URL).run(append(c.args, "-o", "plain")...)

				assert.Zero(t, res.exitCode, "stderr: %s", res.stderr)
				assert.Contains(t, res.stdout, "ID1|"+tt.want+"|")
			})
		}
	}
}
