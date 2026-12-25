package workout

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/obay/hevycli/internal/api"
)

func mustLoad(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	return loc
}

func TestLocalDayStart(t *testing.T) {
	la := mustLoad(t, "America/Los_Angeles")
	santiago := mustLoad(t, "America/Santiago")

	tests := []struct {
		name   string
		loc    *time.Location
		date   string
		offset int
		want   string // RFC 3339 in UTC
	}{
		{name: "LA winter midnight", loc: la, date: "2026-12-13", want: "2026-12-13T08:00:00Z"},
		{name: "LA next day", loc: la, date: "2026-12-13", offset: 1, want: "2026-12-14T08:00:00Z"},
		{name: "LA month rollover", loc: la, date: "2026-12-31", offset: 1, want: "2027-01-01T08:00:00Z"},
		// 2026-03-08 is 23 hours long in LA: the next day starts 23h later.
		{name: "LA spring-forward day", loc: la, date: "2026-03-08", offset: 1, want: "2026-03-09T07:00:00Z"},
		// Santiago skips 00:00-01:00 on 2026-09-06; the day starts at 01:00 -03.
		{name: "Santiago skipped midnight", loc: santiago, date: "2026-09-06", want: "2026-09-06T04:00:00Z"},
		{name: "UTC", loc: time.UTC, date: "2026-12-13", want: "2026-12-13T00:00:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withLocal(t, tt.loc)
			got, err := localDayStart(tt.date, tt.offset)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got.UTC().Format(time.RFC3339))
		})
	}

	t.Run("invalid date", func(t *testing.T) {
		_, err := localDayStart("2026-13-01", 0)
		assert.Error(t, err)
	})
}

// Regression test: where clocks go back at or just after midnight, 00:00
// happens twice and the day starts at the first one. The since and until bounds
// used the second in Amman, an hour late.
func TestLocalDayStart_RepeatedMidnight(t *testing.T) {
	tests := []struct {
		zone string
		date string
		want string // RFC 3339 in UTC
	}{
		// 01:00 +03 went back to 00:00 +02.
		{zone: "Asia/Amman", date: "2021-10-29", want: "2021-10-28T21:00:00Z"},
		// 01:00 -04 went back to 00:00 -05.
		{zone: "America/Havana", date: "2021-11-07", want: "2021-11-07T04:00:00Z"},
	}
	for _, tt := range tests {
		t.Run(tt.zone, func(t *testing.T) {
			withLocal(t, mustLoad(t, tt.zone))
			want, err := time.Parse(time.RFC3339, tt.want)
			require.NoError(t, err)

			// since is the start of the day.
			r, err := parseDateRange(tt.date, true, "", false)
			require.NoError(t, err)
			assert.Equal(t, tt.want, r.since.UTC().Format(time.RFC3339), "since")

			// until the day before is exclusive and ends at the same instant.
			dayBefore := want.In(time.Local).Add(-time.Hour).Format(time.DateOnly)
			r, err = parseDateRange("", false, dayBefore, true)
			require.NoError(t, err)
			assert.Equal(t, tt.want, r.until.UTC().Format(time.RFC3339), "until")
		})
	}
}

func TestParseDateRange_LocalDay(t *testing.T) {
	withLocal(t, mustLoad(t, "America/Los_Angeles"))

	r, err := parseDateRange("2026-12-13", true, "2026-12-13", true)
	require.NoError(t, err)

	at := func(s string) api.Workout {
		ts, err := time.Parse(time.RFC3339, s)
		require.NoError(t, err)
		return api.Workout{ID: s, StartTime: ts}
	}
	workouts := []api.Workout{
		at("2026-12-14T07:30:00Z"), // 23:30 Pacific on the 13th: in
		at("2026-12-13T08:00:00Z"), // 00:00 Pacific on the 13th: in
		at("2026-12-13T07:59:59Z"), // 23:59:59 Pacific on the 12th: out
		at("2026-12-14T08:00:00Z"), // 00:00 Pacific on the 14th: out
	}
	var got []string
	for _, w := range filterByDate(workouts, r) {
		got = append(got, w.ID)
	}
	assert.Equal(t, []string{"2026-12-14T07:30:00Z", "2026-12-13T08:00:00Z"}, got)
}
