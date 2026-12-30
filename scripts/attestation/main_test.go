package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const record = `# Attestations

The example 2030-01-01 in the text does not count.

| Not the record | Note |
| -------------- | ---- |
| 2030-01-01     | x    |

## Record

| Date       | By    | Commit    | Result |
| ---------- | ----- | --------- | ------ |
| 2027-01-10 | @obay | ` + "`abc1234`" + ` | True   |
| 2026-10-02 | @obay | ` + "`def5678`" + ` | True   |

## Something else

| 2031-01-01 | @obay | x | x |
`

const emptyRecord = "# Attestations\n\n## Record\n\nNobody has attested the documents yet.\n"

func remind(t *testing.T, document, today string) string {
	t.Helper()
	var out strings.Builder
	require.NoError(t, run([]string{today}, strings.NewReader(document), &out))
	return out.String()
}

func TestNoReminderWhileTheNewestAttestationIsRecent(t *testing.T) {
	assert.Empty(t, remind(t, record, "2027-01-10"))
	assert.Empty(t, remind(t, record, "2027-03-26"))
}

func TestReminderStartsTwoWeeksBeforeTheQuarterEnds(t *testing.T) {
	text := remind(t, record, "2027-03-27")
	assert.Contains(t, text, "2027-01-10")
	assert.Contains(t, text, "due on 2027-04-10")
	assert.Contains(t, text, "docs/policy/attestations.md")
}

func TestReminderSaysWhenTheAttestationIsOverdue(t *testing.T) {
	assert.NotContains(t, remind(t, record, "2027-04-10"), "overdue")
	assert.Contains(t, remind(t, record, "2027-04-11"), "overdue since 2027-04-10")
}

func TestReminderWhenNobodyHasAttestedYet(t *testing.T) {
	assert.Contains(t, remind(t, emptyRecord, "2027-01-05"), "Nobody has attested")
}

// A record that cannot be read must fail the workflow. Silence would look the
// same as "not due yet".
func TestARecordThatCannotBeReadIsAnError(t *testing.T) {
	for name, tt := range map[string]struct{ document, today, want string }{
		"no record section":  {"# Attestations\n", "2027-01-05", "## Record"},
		"date with a typo":   {strings.Replace(record, "2027-01-10", "2027-13-10", 1), "2027-02-01", "2027-13-10"},
		"date in the future": {strings.Replace(record, "2027-01-10", "2072-01-10", 1), "2027-02-01", "2072-01-10"},
		"wrong today":        {record, "tomorrow", "tomorrow"},
	} {
		t.Run(name, func(t *testing.T) {
			var out strings.Builder
			err := run([]string{tt.today}, strings.NewReader(tt.document), &out)
			require.ErrorContains(t, err, tt.want)
			assert.Empty(t, out.String())
		})
	}
}
