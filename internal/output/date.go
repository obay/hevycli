package output

import "time"

// Date formats t in its own time zone with layout, or returns "-" when t is
// zero, which means that the API sent no time.
func Date(t time.Time, layout string) string {
	if t.IsZero() {
		return "-"
	}
	return t.Format(layout)
}

// LocalDate is Date in the local time zone.
func LocalDate(t time.Time, layout string) string {
	return Date(t.Local(), layout)
}
