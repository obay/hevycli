package routine

import (
	"strings"
	"testing"

	"github.com/obay/hevycli/internal/api"
	"github.com/obay/hevycli/internal/cmdutil"
	"github.com/obay/hevycli/internal/config"
	"github.com/obay/hevycli/internal/output"
)

func TestPrintRoutineDetails_SetRow(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	n := func(v int) *int { return &v }
	tests := []struct {
		name  string
		set   api.Set
		units string
		want  string
	}{
		{name: "fixed reps", set: api.Set{Index: 0, SetType: api.SetTypeNormal, WeightKg: f(60), Reps: n(8)}, want: "1|normal|60.0 kg|8"},
		{name: "range", set: api.Set{Index: 1, WeightKg: f(60), RepRange: &api.RepRange{Start: f(8), End: f(12.5)}}, want: "2|normal|60.0 kg|8-12.5"},
		{name: "start only", set: api.Set{RepRange: &api.RepRange{Start: f(8)}}, want: "1|normal|-|8+"},
		{name: "end only", set: api.Set{RepRange: &api.RepRange{End: f(12)}}, want: "1|normal|-|≤12"},
		{name: "empty range", set: api.Set{RepRange: &api.RepRange{}}, want: "1|normal|-|-"},
		{name: "no reps or weight", set: api.Set{SetType: api.SetTypeWarmup}, want: "1|warmup|-|-"},
		{name: "imperial", set: api.Set{WeightKg: f(100), Reps: n(5)}, units: "imperial", want: "1|normal|220.5 lbs|5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.DefaultConfig()
			cfg.Display.Units = tt.units
			printer := cmdutil.Printer{Format: output.FormatPlain, Formatter: output.NewFormatter(output.Options{Format: output.FormatPlain}), Config: cfg}
			r := &api.Routine{Exercises: []api.Exercise{{Sets: []api.Set{tt.set}}}}

			got := captureStdout(t, func() { printRoutineDetails(r, printer) })

			if !strings.HasSuffix(got, "   "+tt.want+"\n") {
				t.Errorf("printRoutineDetails(%+v, %q) = %q, want a row %q", tt.set, tt.units, got, tt.want)
			}
		})
	}
}

// TestPrintRoutineDetails_SetColumns checks the set rows that routine get
// prints, so it fails if the Weight or Reps column is dropped from the table.
func TestPrintRoutineDetails_SetColumns(t *testing.T) {
	weight, reps := 60.0, 8
	start, end := 8.0, 12.0
	r := &api.Routine{
		Title: "Push Day",
		Exercises: []api.Exercise{{
			Title: "Bench Press",
			Sets: []api.Set{
				{Index: 0, SetType: api.SetTypeNormal, WeightKg: &weight, Reps: &reps},
				{Index: 1, SetType: api.SetTypeNormal, WeightKg: &weight, RepRange: &api.RepRange{Start: &start, End: &end}},
			},
		}},
	}
	tests := []struct {
		format output.FormatType
		want   string
	}{
		{format: output.FormatPlain, want: `
   1|normal|60.0 kg|8
   2|normal|60.0 kg|8-12
`},
		{format: output.FormatTable, want: `
   │Set│Type  │Weight │Reps│
   ├───┼──────┼───────┼────┤
   │1  │normal│60.0 kg│8   │
   │2  │normal│60.0 kg│8-12│
`},
	}
	for _, tt := range tests {
		t.Run(string(tt.format), func(t *testing.T) {
			formatter := output.NewFormatter(output.Options{Format: tt.format, NoColor: true})
			out := captureStdout(t, func() {
				printRoutineDetails(r, cmdutil.Printer{Format: tt.format, Formatter: formatter, Config: config.DefaultConfig()})
			})
			if !strings.Contains(out, tt.want) {
				t.Errorf("printRoutineDetails() output = %s\nwant it to contain %s", out, tt.want)
			}
		})
	}
}
