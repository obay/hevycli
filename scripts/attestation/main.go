// Command attestation prints a reminder when the documents have to be attested
// again. It reads docs/policy/attestations.md on standard input and takes
// today's date:
//
//	go run ./scripts/attestation 2027-03-31 < docs/policy/attestations.md
//
// It prints nothing while no attestation is due. The attestation workflow opens
// an issue with what it prints. It never writes a date: only the owner can say
// that the documents are true.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const (
	recordHeading = "## Record"
	monthsValid   = 3
	noticeDays    = 14
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "attestation:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: attestation <today> < docs/policy/attestations.md")
	}
	today, err := time.Parse(time.DateOnly, args[0])
	if err != nil {
		return fmt.Errorf("read today's date: %w", err)
	}
	document, err := io.ReadAll(in)
	if err != nil {
		return fmt.Errorf("read the attestations: %w", err)
	}
	last, err := newest(string(document), today)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, reminder(last, today))
	return err
}

// newest returns the latest date in the table under "## Record", or the zero
// time when the table has no rows. A date that cannot be right is an error,
// because it would silence the reminder.
func newest(document string, today time.Time) (time.Time, error) {
	var last time.Time
	found, inRecord := false, false
	for _, line := range strings.Split(strings.ReplaceAll(document, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "## ") {
			inRecord = strings.TrimSpace(line) == recordHeading
			found = found || inRecord
		}
		if !inRecord || !strings.HasPrefix(line, "|") {
			continue
		}
		cell, _, _ := strings.Cut(line[1:], "|")
		cell = strings.TrimSpace(cell)
		if cell == "Date" || strings.Trim(cell, "-:") == "" {
			continue
		}
		date, err := time.Parse(time.DateOnly, cell)
		if err != nil {
			return time.Time{}, fmt.Errorf("read the record: %w", err)
		}
		if date.After(today) {
			return time.Time{}, fmt.Errorf("the record has a date in the future: %s", cell)
		}
		if date.After(last) {
			last = date
		}
	}
	if !found {
		return time.Time{}, fmt.Errorf("the document has no heading %q", recordHeading)
	}
	return last, nil
}

// reminder returns the text of the issue, or "" when nothing is due.
func reminder(last, today time.Time) string {
	due := last.AddDate(0, monthsValid, 0)
	var state string
	switch {
	case last.IsZero():
		state = "Nobody has attested the documents yet."
	case today.After(due):
		state = fmt.Sprintf("The last attestation was on %s. The next one is overdue since %s.",
			last.Format(time.DateOnly), due.Format(time.DateOnly))
	case today.AddDate(0, 0, noticeDays).Before(due):
		return ""
	default:
		state = fmt.Sprintf("The last attestation was on %s. The next one is due on %s.",
			last.Format(time.DateOnly), due.Format(time.DateOnly))
	}
	return state + `

The owner of the documents has to say at least every quarter that they are still true. The steps and the record are in ` + "`docs/policy/attestations.md`" + `.

Close this issue when the new line in the record is on ` + "`main`" + `. If it is closed without one, the workflow opens another.
`
}
