package workout

import (
	"fmt"
	"sort"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

// maxEventsPageSize is the largest pageSize GET /workouts/events accepts.
const maxEventsPageSize = 10

var (
	eventsSince string
	eventsType  string
	eventsLimit int
	eventsPage  int
	eventsAll   bool
)

var eventsCmd = &cobra.Command{
	Use:   "events",
	Short: "Get workout change events",
	Long: `Get workout events (updates and deletes), newest first.

Choose exactly one way to fetch them:

  --since DATE      every event since local midnight of DATE (YYYY-MM-DD), all pages
  --all             every event in your history, all pages
  --page, --limit   one page of your history (up to 10 events per page)

The three cannot be combined. --type filters the fetched events by type.

This is useful for syncing workout data or detecting changes. --since and
--all fetch from page 1 at 10 events per request. They are not a consistent
snapshot: a workout changed while they are paging can appear on two pages (it
is kept once, with its latest event), and such changes can also shift an
event past a page boundary so that it is skipped. Running the same command
again and comparing reduces such gaps but cannot rule them out. Events without
a time are listed last.

Plain output (-o plain) prints one event per line as type|workout_id|time. The
time is local, with its offset, such as 2026-12-24T18:00:00-08:00. It is empty
for a deleted event without deleted_at.`,
	Example: `  hevycli workout events --since 2024-01-01 --type updated
  hevycli workout events --all -o json                      # Your whole history, as JSON
  hevycli workout events --page 2 --limit 5                 # One page`,
	RunE: runEvents,
}

func init() {
	registerEventsFlags(eventsCmd)
	Cmd.AddCommand(eventsCmd)
}

// registerEventsFlags adds the events flags to cmd. --since, --all and
// --page/--limit are three exclusive ways to fetch, and one is required.
func registerEventsFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.StringVar(&eventsSince, "since", "", "Fetch every event since date (YYYY-MM-DD, local time)")
	flags.BoolVar(&eventsAll, "all", false, "Fetch every event in your history")
	flags.IntVar(&eventsPage, "page", 1, "Fetch one page: page number")
	flags.IntVar(&eventsLimit, "limit", 10, "Fetch one page: events per page (1-10)")
	flags.StringVar(&eventsType, "type", "", "Filter by event type: updated, deleted")

	cmd.MarkFlagsOneRequired("since", "all", "page", "limit")
	cmd.MarkFlagsMutuallyExclusive("since", "all")
	cmd.MarkFlagsMutuallyExclusive("since", "page")
	cmd.MarkFlagsMutuallyExclusive("since", "limit")
	cmd.MarkFlagsMutuallyExclusive("all", "page")
	cmd.MarkFlagsMutuallyExclusive("all", "limit")
}

func runEvents(cmd *cobra.Command, args []string) error {
	// --since and --all both fetch every page; cobra has already checked that
	// exactly one fetch mode was chosen.
	sinceSet := cmd.Flags().Changed("since")
	fetchAll := eventsAll || sinceSet
	if err := validateEventsFlags(fetchAll, eventsLimit, eventsPage, eventsType); err != nil {
		return err
	}

	// Parse the since date. Without --since, sinceTime stays zero, which
	// fetches from the start of your history. An empty --since is an invalid
	// date, not a missing flag.
	var sinceTime time.Time
	if sinceSet {
		t, err := localDayStart(eventsSince, 0)
		if err != nil {
			return cmdutil.InvalidInputf("invalid --since %q: use YYYY-MM-DD", eventsSince)
		}
		sinceTime = t
	}

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	res, err := fetchEvents(client, sinceTime, fetchAll, eventsPage, eventsLimit)
	if err != nil {
		return fmt.Errorf("failed to fetch workout events: %w", err)
	}
	filteredEvents := filterEventsByType(res.WorkoutEvents, eventsType)

	steps := eventsSteps(cmd, filteredEvents, res, fetchAll)

	// Output based on format
	switch {
	case printer.Structured():
		return printer.PrintWithNext(map[string]interface{}{
			"events": filteredEvents,
			"pagination": map[string]interface{}{
				"page":       res.Page,
				"page_count": res.PageCount,
			},
		}, steps)

	case printer.Format == output.FormatPlain:
		for _, event := range filteredEvents {
			output.Printf("%s|%s|%s\n",
				output.Sanitize(string(event.Type)),
				output.Sanitize(event.WorkoutID()),
				formatEventTime(event, time.RFC3339))
		}
	default: // table
		if len(filteredEvents) == 0 {
			if eventsSince != "" {
				output.Println("No workout events found since", eventsSince)
			} else {
				output.Println("No workout events found")
			}
			printer.NextAfterList(steps)
			return nil
		}

		color := func(code string) lipgloss.Style {
			if !printer.Color {
				return lipgloss.NewStyle()
			}
			return lipgloss.NewStyle().Foreground(lipgloss.Color(code))
		}
		rows := make([][]string, len(filteredEvents))
		for i, event := range filteredEvents {
			typeStr := output.Sanitize(string(event.Type))
			switch event.Type {
			case api.EventTypeUpdated:
				typeStr = color("12").Render("updated")
			case api.EventTypeDeleted:
				typeStr = color("9").Render("deleted")
			}

			title := "-"
			if event.Workout != nil {
				title = output.Sanitize(event.Workout.Title)
			}

			rows[i] = []string{
				typeStr,
				output.Sanitize(event.WorkoutID()),
				title,
				formatEventTime(event, "2006-01-02 15:04:05"),
			}
		}

		t := table.New().
			Border(lipgloss.NormalBorder()).
			BorderStyle(color("240")).
			Headers("Type", "Workout ID", "Title", "Time").
			Rows(rows...)

		output.Println(t)

		// The list commands do not say either that more pages exist, and
		// scripts get page and page_count from JSON output.
		if quiet, _ := cmd.Flags().GetBool("quiet"); quiet {
			return nil
		}
		if fetchAll {
			output.Printf("\nAll %d page(s), %d event(s)\n", res.Page, len(filteredEvents))
		} else {
			output.Printf("\nPage %d of %d\n", res.Page, res.PageCount)
		}
	}

	printer.NextAfterList(steps)
	return nil
}

// validateEventsFlags rejects flag values the API would refuse or that would
// silently match nothing. --limit and --page only apply when fetching one page,
// so they are not checked when all pages are fetched.
func validateEventsFlags(all bool, limit, page int, eventType string) error {
	if all {
		return validateEventType(eventType)
	}
	if limit < 1 || limit > maxEventsPageSize {
		return cmdutil.InvalidInputf("invalid --limit %d: must be between 1 and %d", limit, maxEventsPageSize)
	}
	if page < 1 {
		return cmdutil.InvalidInputf("invalid --page %d: must be a positive integer", page)
	}
	return validateEventType(eventType)
}

// validateEventType rejects an unknown --type, which would match nothing.
func validateEventType(eventType string) error {
	switch api.EventType(eventType) {
	case "", api.EventTypeUpdated, api.EventTypeDeleted:
		return nil
	default:
		return cmdutil.InvalidInputf("invalid --type %q: must be %q or %q", eventType, api.EventTypeUpdated, api.EventTypeDeleted)
	}
}

// fetchEvents returns one page of events, or every page when all is true.
// With all, each workout appears once (see mergeEventPage), events are sorted
// newest first, Page is the last page fetched, and PageCount is the count the
// last response reported (0 for an empty feed).
func fetchEvents(client *api.Client, since time.Time, all bool, page, limit int) (*api.WorkoutEventsResponse, error) {
	if !all {
		return client.GetWorkoutEvents(since, page, limit)
	}

	combined := &api.WorkoutEventsResponse{}
	pos := make(map[string]int)
	for p := 1; ; p++ {
		resp, err := client.GetWorkoutEvents(since, p, maxEventsPageSize)
		if err != nil {
			return nil, err
		}
		if resp.Page != p {
			return nil, fmt.Errorf("requested page %d of workout events but the API returned page %d", p, resp.Page)
		}
		combined.WorkoutEvents = mergeEventPage(combined.WorkoutEvents, resp.WorkoutEvents, pos)
		combined.Page = p
		combined.PageCount = resp.PageCount
		if p >= resp.PageCount {
			sortEventsNewestFirst(combined.WorkoutEvents)
			return combined, nil
		}
	}
}

// filterEventsByType keeps the events of eventType, or all events when
// eventType is empty. It never returns nil, so JSON output shows [] rather
// than null when nothing matches.
func filterEventsByType(events []api.WorkoutEvent, eventType string) []api.WorkoutEvent {
	filtered := make([]api.WorkoutEvent, 0, len(events))
	for _, event := range events {
		if eventType == "" || string(event.Type) == eventType {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

// mergeEventPage appends the events of a later page. A workout that changed
// while --all was paging can appear on two pages; it is kept once, with the
// event that supersedes the other. pos maps workout IDs to their index in
// events and is updated in place, so callers keep one map for the whole fetch.
// Events without a workout ID are always kept.
func mergeEventPage(events, page []api.WorkoutEvent, pos map[string]int) []api.WorkoutEvent {
	for _, e := range page {
		id := e.WorkoutID()
		if i, ok := pos[id]; ok && id != "" {
			if supersedes(e, events[i]) {
				events[i] = e
			}
			continue
		}
		if id != "" {
			pos[id] = len(events)
		}
		events = append(events, e)
	}
	return events
}

// supersedes reports whether event a should replace event b for the same
// workout. A deletion is final, so a deletion without a time replaces an
// update and is never replaced by one, and a deletion wins a tie with an
// update; otherwise the later event wins.
func supersedes(a, b api.WorkoutEvent) bool {
	aDeleted, bDeleted := a.Type == api.EventTypeDeleted, b.Type == api.EventTypeDeleted
	if aDeleted && !bDeleted && a.Time().IsZero() {
		return true
	}
	if bDeleted && !aDeleted && b.Time().IsZero() {
		return false
	}
	if a.Time().Equal(b.Time()) {
		return aDeleted && !bDeleted
	}
	return a.Time().After(b.Time())
}

// sortEventsNewestFirst restores newest-first order after mergeEventPage
// replaced events. Events without a time go last, in their original order.
func sortEventsNewestFirst(events []api.WorkoutEvent) {
	sort.SliceStable(events, func(i, j int) bool {
		ti, tj := events[i].Time(), events[j].Time()
		if ti.IsZero() || tj.IsZero() {
			return !ti.IsZero() && tj.IsZero()
		}
		return ti.After(tj)
	})
}

// formatEventTime formats the event's change time in the local time zone, or
// returns "" when the event carries no time (a deleted event may omit
// deleted_at).
func formatEventTime(e api.WorkoutEvent, layout string) string {
	t := e.Time()
	if t.IsZero() {
		return ""
	}
	return t.Local().Format(layout)
}

// eventsSteps returns the next commands after these events. A deleted workout cannot be
// read again.
func eventsSteps(cmd *cobra.Command, events []api.WorkoutEvent, res *api.WorkoutEventsResponse, fetchedAll bool) []string {
	first := cmdutil.Step(cmd, "workout list", nil)
	for _, event := range events {
		if event.Workout != nil {
			first = cmdutil.Step(cmd, "workout get", []string{"<workout-id>"})
			break
		}
	}
	steps := []string{first}
	if !fetchedAll {
		steps = append(steps, cmdutil.NextPage(cmd, "workout events", res.Page, res.PageCount, cmdutil.Given(cmd, "type", "limit")...)...)
	}
	return steps
}
