package output

import "time"

// LocalDate formats t in the local time zone with layout, or returns "-" when
// t is zero, which means that the API sent no time.
func LocalDate(t time.Time, layout string) string {
	if t.IsZero() {
		return "-"
	}
	return t.Local().Format(layout)
}
