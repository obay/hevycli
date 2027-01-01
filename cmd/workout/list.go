package workout

import (
	"fmt"
	"sort"
	"time"

	"github.com/spf13/cobra"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/output"
)

// maxListPageSize is the largest pageSize GET /workouts accepts.
const maxListPageSize = 10

// dateLayout is the layout of the --since and --until flags.
const dateLayout = "2006-01-02"

var (
	listLimit int
	listPage  int
	listAll   bool
	listSince string
	listUntil string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List workouts",
	Long: `List your Hevy workouts, newest first.

Without flags, the first page (10 workouts) is shown. To fetch more, choose
one of:

  --all             every workout, all pages
  --since, --until  every workout in a date range (pages through the history)
  --page, --limit   one page (up to 10 workouts per page)

--all, --since/--until and --page/--limit cannot be combined with each other.
--since and --until may be combined.

Dates are YYYY-MM-DD in your local time zone. --since starts at local
midnight; --until includes the whole local day.
--since relies on the API returning workouts newest first: it stops paging
after the first page that holds a workout older than the date.

Fetching every page is not a consistent snapshot: a workout added while it
pages can shift an item onto the next page (it is returned once), and an item
can be missed. Run the command again to check; this cannot be ruled out. If the
number of pages changes while it pages, the fetch starts again once; if it
changes again, the command fails and prints no list.

Examples:
  hevycli workout list                    # First page of workouts
  hevycli workout list --all              # Every workout
  hevycli workout list --since 2024-01-01 # Workouts since a date
  hevycli workout list --since 2024-07-01 --until 2024-07-31
  hevycli workout list --page 2 --limit 5
  hevycli workout list -o json            # Output as JSON`,
	RunE: runList,
}

func init() {
	registerListFlags(listCmd)
}

// registerListFlags adds the list flags to cmd. The fetch modes --all,
// --since/--until and --page/--limit are mutually exclusive.
func registerListFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.IntVar(&listPage, "page", 1, "Fetch one page: page number")
	flags.IntVar(&listLimit, "limit", maxListPageSize, "Fetch one page: workouts per page (1-10)")
	flags.BoolVar(&listAll, "all", false, "Fetch every workout")
	flags.StringVar(&listSince, "since", "", "Fetch every workout since date (YYYY-MM-DD, local time)")
	flags.StringVar(&listUntil, "until", "", "Fetch every workout until the end of date (YYYY-MM-DD, local time)")

	cmd.MarkFlagsMutuallyExclusive("all", "page")
	cmd.MarkFlagsMutuallyExclusive("all", "limit")
	cmd.MarkFlagsMutuallyExclusive("all", "since")
	cmd.MarkFlagsMutuallyExclusive("all", "until")
	cmd.MarkFlagsMutuallyExclusive("since", "page")
	cmd.MarkFlagsMutuallyExclusive("since", "limit")
	cmd.MarkFlagsMutuallyExclusive("until", "page")
	cmd.MarkFlagsMutuallyExclusive("until", "limit")
}

// localDayStart parses a YYYY-MM-DD date and returns the first instant of
// that day in the local time zone. offsetDays shifts the date first, so
// localDayStart(d, 1) is the start of the following day.
//
// Where a DST change skips midnight (for example America/Santiago),
// time.Date can return an instant that is still on the previous local day.
// The day then starts at the zone transition, its first valid instant.
//
// Where clocks go back over midnight (for example Asia/Amman until 2021),
// midnight happens twice and time.Date can return the second one. The day
// then starts at the first.
func localDayStart(date string, offsetDays int) (time.Time, error) {
	d, err := time.Parse(dateLayout, date)
	if err != nil {
		return time.Time{}, err
	}
	want := time.Date(d.Year(), d.Month(), d.Day()+offsetDays, 0, 0, 0, 0, time.UTC)
	t := time.Date(want.Year(), want.Month(), want.Day(), 0, 0, 0, 0, time.Local)
	if y, m, day := t.Date(); y != want.Year() || m != want.Month() || day != want.Day() {
		_, end := t.ZoneBounds()
		return end, nil
	}
	if transition, _ := t.ZoneBounds(); !transition.IsZero() {
		_, before := transition.Add(-time.Second).Zone()
		_, after := t.Zone()
		// Midnight by the offset in force before the transition.
		first := t.Add(time.Duration(after-before) * time.Second)
		if before > after && first.Before(transition) {
			t = first
		}
	}
	return t, nil
}

// listOptions are the parsed fetch options of workout list.
type listOptions struct {
	all   bool
	page  int
	limit int
	dates dateRange
}

// dateRange holds the parsed --since and --until bounds. A bound is applied
// only when its has flag is set, so any valid date works as a bound.
type dateRange struct {
	since    time.Time
	until    time.Time // exclusive: local midnight after the --until day
	hasSince bool
	hasUntil bool
}

// parseDateRange parses the date flags. A flag that was set must hold a valid
// YYYY-MM-DD date, so --since= and --until= are errors.
func parseDateRange(since string, sinceSet bool, until string, untilSet bool) (dateRange, error) {
	var r dateRange
	if sinceSet {
		t, err := localDayStart(since, 0)
		if err != nil {
			return r, cmdutil.InvalidInputf("invalid --since %q: use YYYY-MM-DD", since)
		}
		r.since, r.hasSince = t, true
	}
	if untilSet {
		t, err := localDayStart(until, 1)
		if err != nil {
			return r, cmdutil.InvalidInputf("invalid --until %q: use YYYY-MM-DD", until)
		}
		r.until, r.hasUntil = t, true
	}
	if r.hasSince && r.hasUntil && !r.since.Before(r.until) {
		return r, cmdutil.InvalidInputf("--since %s is after --until %s", since, until)
	}
	return r, nil
}

// isZero reports whether neither bound is set.
func (r dateRange) isZero() bool {
	return !r.hasSince && !r.hasUntil
}

// validate checks the page flags, in page mode only.
func (o listOptions) validate() error {
	if o.all || !o.dates.isZero() {
		return nil
	}
	return cmdutil.ValidatePageFlags(o.page, o.limit, maxListPageSize)
}

// fetchWorkouts fetches workouts according to opts: every workout with all,
// a date range with since/until, otherwise one page. The result is never nil,
// so it encodes as [] in JSON. Date-range results are sorted newest first.
// pageCount is the number of pages that one page is of, and otherwise 0.
func fetchWorkouts(client *api.Client, opts listOptions) (workouts []api.Workout, pageCount int, err error) {
	switch {
	case !opts.dates.isZero():
		workouts, err = fetchDateRange(client, opts.dates)
	case opts.all:
		workouts, err = fetchAllWorkouts(client, nil)
	default:
		workouts, pageCount, err = fetchWorkoutsPage(client, opts.page, opts.limit)
	}
	if err != nil {
		return nil, 0, err
	}
	if workouts == nil {
		workouts = []api.Workout{}
	}
	return workouts, pageCount, nil
}

// fetchDateRange returns the workouts within r, newest first.
func fetchDateRange(client *api.Client, r dateRange) ([]api.Workout, error) {
	workouts, err := fetchAllWorkouts(client, r.stopFunc())
	if err != nil {
		return nil, err
	}
	workouts = filterByDate(workouts, r)
	sort.SliceStable(workouts, func(i, j int) bool {
		return workouts[i].StartTime.After(workouts[j].StartTime)
	})
	return workouts, nil
}

// fetchWorkoutsPage returns one page of GET /workouts, and how many there are.
func fetchWorkoutsPage(client *api.Client, page, limit int) ([]api.Workout, int, error) {
	resp, err := client.GetWorkouts(page, limit)
	if err != nil {
		return nil, 0, err
	}
	return resp.Workouts, resp.PageCount, nil
}

// fetchAllWorkouts pages through GET /workouts until the last page or stop.
func fetchAllWorkouts(client *api.Client, stop func([]api.Workout) bool) ([]api.Workout, error) {
	items, err := cmdutil.FetchAllPages(func(page int) ([]api.Workout, int, int, error) {
		resp, err := client.GetWorkouts(page, maxListPageSize)
		if err != nil {
			return nil, 0, 0, err
		}
		return resp.Workouts, resp.Page, resp.PageCount, nil
	}, stop)
	if err != nil {
		return nil, err
	}
	// A record inserted between requests can shift one onto the next page.
	return cmdutil.DedupByID(items, func(w api.Workout) string { return w.ID }), nil
}

// stopFunc returns a paging stop check for --since, or nil without it. The
// API returns workouts newest first, so a page holding a workout older than
// --since is the last one that can match. Workouts without a start time are
// ignored.
func (r dateRange) stopFunc() func([]api.Workout) bool {
	if !r.hasSince {
		return nil
	}
	return func(page []api.Workout) bool {
		for _, w := range page {
			if !w.StartTime.IsZero() && w.StartTime.Before(r.since) {
				return true
			}
		}
		return false
	}
}

func runList(cmd *cobra.Command, args []string) error {
	dates, err := parseDateRange(
		listSince, cmd.Flags().Changed("since"),
		listUntil, cmd.Flags().Changed("until"))
	if err != nil {
		return err
	}
	opts := listOptions{all: listAll, page: listPage, limit: listLimit, dates: dates}
	if err := opts.validate(); err != nil {
		return err
	}

	client, cfg, err := cmdutil.NewClient(cmd)
	if err != nil {
		return err
	}

	printer := cmdutil.NewPrinter(cmd, cfg)

	allWorkouts, pageCount, err := fetchWorkouts(client, opts)
	if err != nil {
		return fmt.Errorf("failed to fetch workouts: %w", err)
	}

	steps := listSteps(cmd, opts, len(allWorkouts), pageCount)
	if printer.Structured() {
		result := map[string]interface{}{
			"workouts": allWorkouts,
			"count":    len(allWorkouts),
		}
		return printer.PrintWithNext(result, steps)
	}

	// Table or plain output
	table := output.NewSimpleTable([]string{"ID", "Title", "Date", "Duration", "Exercises"})

	for _, w := range allWorkouts {
		duration := workoutDuration(&w)
		date := output.LocalDate(w.StartTime, cfg.Display.DateFormat)
		table.AddRow(
			w.ID,
			output.Truncate(output.Sanitize(w.Title), 30),
			date,
			duration,
			fmt.Sprintf("%d", w.ExerciseCount()),
		)
	}

	out, err := printer.Formatter.Format(table)
	if err != nil {
		return err
	}
	output.Println(out)

	if quiet, _ := cmd.Flags().GetBool("quiet"); printer.Format == output.FormatTable && !quiet {
		output.Printf("\nShowing %d workout(s)\n", len(allWorkouts))
	}

	printer.NextAfterList(steps)
	return nil
}

// filterByDate returns the workouts that start within the date range:
// at or after since, and before the local midnight following the until day.
func filterByDate(workouts []api.Workout, r dateRange) []api.Workout {
	var filtered []api.Workout
	for _, w := range workouts {
		// Workouts without a start time have an unknown date.
		if w.StartTime.IsZero() {
			continue
		}
		if r.hasSince && w.StartTime.Before(r.since) {
			continue
		}
		if r.hasUntil && !w.StartTime.Before(r.until) {
			continue
		}
		filtered = append(filtered, w)
	}
	return filtered
}

// workoutDuration returns the duration of w for human output, or "-" when the
// API sent no start or no end time, which leaves the duration unknown.
func workoutDuration(w *api.Workout) string {
	if w.StartTime.IsZero() || w.EndTime.IsZero() {
		return "-"
	}
	return formatDuration(w.Duration())
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// listSteps returns the next commands after a list of count workouts.
func listSteps(cmd *cobra.Command, opts listOptions, count, pageCount int) []string {
	switch {
	case count > 0:
		return append([]string{cmdutil.Step(cmd, "workout get", []string{"<workout-id>"})},
			cmdutil.NextPage(cmd, "workout list", opts.page, pageCount, cmdutil.Given(cmd, "limit")...)...)
	case opts.page > 1 || cmd.Flags().Changed("since") || cmd.Flags().Changed("until"):
		return []string{cmdutil.Step(cmd, "workout list", nil)}
	}
	return []string{cmdutil.Step(cmd, "workout create", nil, "--file <workout.json>")}
}
