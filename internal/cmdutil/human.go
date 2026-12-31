package cmdutil

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/output"
)

// The view for people shows every field that JSON has, with exact values. Plain is
// printed by the same code, and keeps the lines and the rounding that scripts know.

// Human reports whether the view for people is printed, and not plain.
func (p Printer) Human() bool { return p.Format != output.FormatPlain }

// Time returns t in local time as a day and a time, and to the second with its offset
// with --verbose.
func (p Printer) Time(t time.Time) string {
	return p.localTime(t, p.Config.Display.DateFormat+" "+p.Config.Display.TimeFormat)
}

// Day is Time without the time of day, which --verbose adds.
func (p Printer) Day(t time.Time) string { return p.localTime(t, p.Config.Display.DateFormat) }

func (p Printer) localTime(t time.Time, layout string) string {
	if p.Human() && p.Verbose {
		layout = time.RFC3339
	}
	return output.LocalDate(t, layout)
}

// New labels do not end in "ID:". A script that looks for "ID:" finds the one of the
// record, as before.

// PrintTime prints a line for a time in the view for people, if Hevy sent one.
func (p Printer) PrintTime(label string, t time.Time) {
	if p.Human() && !t.IsZero() {
		output.Printf("%s: %s\n", label, p.Time(t))
	}
}

// PrintText prints a line for a value in the view for people, unless it is empty.
func (p Printer) PrintText(label, value string) {
	if p.Human() && value != "" {
		output.Printf("%s: %s\n", label, output.SanitizeLines(value))
	}
}

// PrintExercises prints the exercises of a workout, or of a routine, with their sets.
func (p Printer) PrintExercises(exercises []api.Exercise, routine bool) {
	for i, ex := range exercises {
		output.Printf("\n%d. %s\n", i+1, output.Sanitize(ex.Title))
		if ex.Notes != "" {
			output.Printf("   Notes: %s\n", output.SanitizeLines(ex.Notes))
		}
		if p.Human() {
			p.printNotes(ex)
			if ex.ExerciseTemplateID != "" {
				output.Printf("   Template: %s\n", output.Sanitize(ex.ExerciseTemplateID))
			}
			if ex.SupersetID != nil {
				output.Printf("   Superset: %d\n", *ex.SupersetID)
			}
			if ex.RestSeconds != nil {
				output.Printf("   Rest: %s\n", formatSeconds(*ex.RestSeconds))
			}
		}
		if routine {
			output.Printf("   Sets: %d\n", len(ex.Sets))
			if len(ex.Sets) == 0 {
				continue
			}
		}
		text, _ := p.Formatter.Format(p.setTable(ex.Sets, routine))
		for _, line := range strings.Split(text, "\n") {
			output.Printf("   %s\n", line)
		}
	}
}

// printNotes prints the separate notes of an exercise. Hevy sends a single note as the
// notes of the exercise too, so only its ID and time are added then.
func (p Printer) printNotes(ex api.Exercise) {
	origin := func(note api.ExerciseNote) string {
		text := "Note ref: " + output.Sanitize(note.ID)
		if !note.CreatedAt.IsZero() {
			text += ", created " + p.Time(note.CreatedAt)
		}
		return text
	}
	notes := ex.PinnedNotes
	if len(notes) == 1 && strings.TrimSpace(notes[0].Content) == strings.TrimSpace(ex.Notes) {
		output.Printf("   %s\n", origin(notes[0]))
		return
	}
	if len(notes) > 0 {
		output.Printf("   Separate notes (%d):\n", len(notes))
	}
	for i, note := range notes {
		content := strings.ReplaceAll(output.SanitizeLines(note.Content), "\n", "\n        ")
		output.Printf("     %d. %s\n        %s\n", i+1, content, origin(note))
	}
}

// setTable lays out sets. The first columns are always there. In the view for people a
// column follows for every other field that one of the sets has.
func (p Printer) setTable(sets []api.Set, routine bool) *output.SimpleTable {
	type column struct {
		name   string
		cell   func(api.Set) string // "" when the set has no value
		always bool
	}
	columns := []column{
		{"Set", func(s api.Set) string { return strconv.Itoa(s.Index + 1) }, true},
		{"Type", func(s api.Set) string {
			if s.SetType == "" && routine {
				return string(api.SetTypeNormal)
			}
			return string(s.SetType)
		}, true},
		{"Weight", func(s api.Set) string { return p.weight(s.WeightKg) }, true},
		{"Reps", func(s api.Set) string {
			if s.Reps != nil {
				return strconv.Itoa(*s.Reps)
			}
			if routine || p.Human() {
				return formatRepRange(s.RepRange)
			}
			return ""
		}, true},
		{"RPE", func(s api.Set) string {
			if s.RPE == nil {
				return ""
			}
			return p.Decimal(*s.RPE)
		}, !routine},
	}
	if p.Human() {
		number := func(value *float64, unit string) string {
			if value == nil {
				return ""
			}
			return exact(*value) + unit
		}
		columns = append(columns,
			column{"Rep Range", func(s api.Set) string {
				if s.Reps == nil {
					return "" // it is under Reps
				}
				return formatRepRange(s.RepRange)
			}, false},
			column{"Distance", func(s api.Set) string { return number(s.DistanceMeters, " m") }, false},
			column{"Duration", func(s api.Set) string {
				if s.DurationSeconds == nil {
					return ""
				}
				return formatSeconds(*s.DurationSeconds)
			}, false},
			column{"Custom Metric", func(s api.Set) string { return number(s.CustomMetric, "") }, false},
		)
	}

	var headers []string
	rows := make([][]string, len(sets))
	for _, c := range columns {
		shown := c.always
		for _, set := range sets {
			shown = shown || p.Human() && c.cell(set) != ""
		}
		if !shown {
			continue
		}
		headers = append(headers, c.name)
		for i, set := range sets {
			cell := c.cell(set)
			if cell == "" && c.name != "Type" {
				cell = "-"
			}
			rows[i] = append(rows[i], cell)
		}
	}
	table := output.NewSimpleTable(headers)
	for _, row := range rows {
		table.AddRow(row...)
	}
	return table
}

func (p Printer) weight(kg *float64) string {
	if kg == nil || !p.Human() || p.Config.Display.Units == "imperial" {
		return output.FormatWeight(kg, p.Config.Display.Units)
	}
	return p.Decimal(*kg) + " kg"
}

// Decimal returns a number with at least one decimal: exact for people, and rounded to
// one in plain.
func (p Printer) Decimal(value float64) string {
	text := exact(value)
	if !p.Human() || !strings.Contains(text, ".") {
		return fmt.Sprintf("%.1f", value)
	}
	return text
}

func exact(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }

func formatRepRange(r *api.RepRange) string {
	switch {
	case r == nil || r.Start == nil && r.End == nil:
		return ""
	case r.End == nil:
		return fmt.Sprintf("%g+", *r.Start)
	case r.Start == nil:
		return fmt.Sprintf("≤%g", *r.End)
	}
	return fmt.Sprintf("%g-%g", *r.Start, *r.End)
}

// formatSeconds returns 465 seconds as "7m 45s".
func formatSeconds(seconds int) string {
	switch {
	case seconds >= 3600:
		return fmt.Sprintf("%dh %dm %ds", seconds/3600, seconds/60%60, seconds%60)
	case seconds >= 60:
		return fmt.Sprintf("%dm %ds", seconds/60, seconds%60)
	}
	return fmt.Sprintf("%ds", seconds)
}
